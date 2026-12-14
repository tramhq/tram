socket, mode = ARGV
abort unless socket && File.socket?(socket) && %w[cold warm locked].include?(mode)
gem "activerecord", "8.1.4.1"
require "active_record"
require "mysql2"

ActiveRecord::Base.establish_connection(adapter: "mysql2", host: "localhost", socket: socket,
  database: "tram_test", username: "editor", encoding: "utf8mb4",
  variables: { innodb_lock_wait_timeout: 8 })
class Post < ActiveRecord::Base; end
class Bookmark < ActiveRecord::Base; end
class ReaderVersion < ActiveRecord::Base; end

$stdout.sync = true
puts Post.connection.select_value("SELECT CONNECTION_ID()")

# Record when MySQL actually saw BEGIN. Active Record can defer it.
trace = []
ActiveSupport::Notifications.subscribe("sql.active_record") do |*args|
  case args.last.fetch(:sql).squish
  when /\ABEGIN/i then trace << "begin"
  when /SHOW FULL FIELDS FROM `posts`/i then trace << "columns"
  when /FROM information_schema\.statistics .*table_name = 'posts'/i then trace << "key"
  when /FROM `posts` .*FOR UPDATE/i then trace << "lock"
  end
end

if mode == "warm"
  Post.columns
  Post.primary_key
end

Post.transaction do
  post = Post.lock.find(7)
  post.update!(title: "Revised")
  bookmarks = Bookmark.where(post_id: post.id)
  bookmarks = bookmarks.lock("FOR SHARE") if mode == "locked"
  readers = bookmarks.pluck(:reader_id)
  changed = ReaderVersion.where(reader_id: readers).update_all("revision = revision + 1")
  raise unless changed == readers.size

  puts trace.join(",")
  raise unless STDIN.gets == "commit\n"
end
