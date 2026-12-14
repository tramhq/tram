socket, mode, action = ARGV
abort "expected the disposable MySQL socket" unless socket && File.socket?(socket)
gem "activerecord", "8.1.4.1"
require "mysql2"
require "active_record"

ActiveRecord::Base.establish_connection(adapter: "mysql2", host: "localhost", socket: socket,
                                        database: "tram_test", username: "editor", encoding: "utf8mb4")
class User < ActiveRecord::Base; end
class Comment < ActiveRecord::Base; end

rule = { "cascade" => :cascade, "nullify" => :nullify, "delete" => :restrict, "update" => :restrict }.fetch(mode)
case action
when "setup"
  ActiveRecord::Schema.verbose = false
  ActiveRecord::Schema.define do
    execute "DROP VIEW IF EXISTS public_replies"
    [:comments, :posts, :users].each { |table| drop_table table, if_exists: true }
    create_table(:users) { |t| t.string :name }
    create_table(:posts) { |t| t.bigint :revision, null: false, default: 0 }
    create_table :comments do |t|
      t.references :post, null: false, foreign_key: true
      t.references :user, foreign_key: { on_delete: rule }
      t.string :body, null: false
    end
    # This app masks the original text after a commenter leaves.
    execute <<~SQL
      CREATE VIEW public_replies AS SELECT post_id, id,
        CASE WHEN user_id IS NULL THEN '[removed]' ELSE body END AS body FROM comments
    SQL
    execute "INSERT INTO users(id,name) VALUES (1,'A'),(2,'B')"
    execute "INSERT INTO posts(id) VALUES (7),(8)"
  end
when "rollback", "commit"
  if rule == :restrict
    begin
      User.delete(1)
      abort "expected the foreign key to block deleting the commenter"
    rescue ActiveRecord::InvalidForeignKey
      # The writer must deal with comments first.
    end
  end

  User.transaction do
    replies = Comment.where(user_id: 1)
    replies.delete_all if mode == "delete"
    replies.update_all(user_id: nil) if mode == "update"
    raise unless User.delete(1) == 1 && !replies.exists?
    revision = User.connection.select_value("SELECT revision FROM posts WHERE id=7")
    raise "unexpected revision inside transaction" unless revision == (rule == :restrict ? 3 : 2)
    raise ActiveRecord::Rollback if action == "rollback"
  end
  raise "unexpected commenter after transaction" unless User.exists?(1) == (action == "rollback")
else
  abort "unknown action"
end
