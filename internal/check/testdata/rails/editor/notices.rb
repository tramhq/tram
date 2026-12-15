# Run the original Rails editor against a fresh local SQLite file only.
require "tmpdir"
ARGV.clear
STDIN.reopen(File::NULL)
ENV.delete("PGPASSFILE")
ENV.delete_if { |name, _| name == "DATABASE_URL" || name.end_with?("_DATABASE_URL") }

def correct(version, before, after)
  result = Post.correct(actor_id: 1, id: 1, lock_version: version, title: after)
  raise "correction failed: #{result}" unless result == :saved
  revision = version + 1
  Post.find_by!(id: 1, lock_version: revision, title: after)
  TitleChange.find_by!(post_id: 1, revision: revision, author_id: 1, old_title: before, new_title: after)
end

def check_pending(*revisions)
  actual = PendingTitle.order(:post_id, :revision).pluck(:post_id, :revision)
  raise "unexpected notices #{actual.inspect}" unless actual == revisions.map { |r| [1, r] }
end

Dir.mktmpdir do |dir|
  Dir.chdir(dir) do
    Dir.mkdir("db")
    require_relative "posts"
    config = ActiveRecord::Base.connection_db_config
    unless config.adapter == "sqlite3" && File.expand_path(config.database) == File.expand_path("db/library.sqlite3")
      raise "expected the local fixture"
    end
    seed

    class PendingTitle < ActiveRecord::Base; end
    db = ActiveRecord::Base.lease_connection
    db.execute <<~SQL
      CREATE TABLE pending_titles (
        post_id INTEGER NOT NULL, revision INTEGER NOT NULL, PRIMARY KEY (post_id, revision)
      )
    SQL
    trigger = <<~SQL
      CREATE TRIGGER follow_titles AFTER UPDATE OF title ON posts
      FOR EACH ROW WHEN (OLD.title <> NEW.title)
      BEGIN
        INSERT INTO pending_titles (post_id, revision) VALUES (NEW.id, NEW.lock_version);
      END
    SQL
    db.execute(trigger)
    correct(3, "Fog & Ferrys", "Dawn")
    check_pending(4)
    PendingTitle.where(post_id: 1, revision: 4).delete_all
    check_pending

    class ChangePublished < ActiveRecord::Migration[8.1]
      def change
        change_column_default :posts, :published, from: false, to: true
      end
    end
    raise "expected unpublished by default" unless Post.new.published == false
    ChangePublished.migrate(:up)
    Post.reset_column_information
    sample = Post.create!(author_id: 1, title: "New", slug: "new", body: "New post")
    raise "new default missing" unless sample.reload.published?
    puts "New posts are now published by default."

    correct(4, "Dawn", "Dusk")
    if db.select_value("SELECT 1 FROM sqlite_schema WHERE type = 'trigger' AND name = 'follow_titles'")
      puts "The trigger survived. Checking that revision 5 was recorded."
    else
      check_pending
      puts "Revision 5 committed with history. The trigger and notice are missing."
      # Writers are stopped. Only this verified edit arrived during the gap.
      db.transaction do
        db.execute(trigger)
        PendingTitle.create!(post_id: 1, revision: 5)
      end
    end
    check_pending(5)
    correct(5, "Dusk", "Evening")
    check_pending(5, 6)
    puts "Revisions 5 and 6 are pending. Revision 4 stays read."
  end
end
