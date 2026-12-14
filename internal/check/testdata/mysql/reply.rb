socket, mode, form, post, body = ARGV
abort "expected the disposable MySQL socket" unless socket && File.socket?(socket)
gem "activerecord", "8.1.4.1"
require "mysql2"
require "active_record"

ActiveRecord::Base.establish_connection(adapter: "mysql2", host: "localhost", socket: socket,
                                        database: "tram_test", username: "editor", encoding: "utf8mb4")
class Receipt < ActiveRecord::Base; end
class Comment < ActiveRecord::Base; end
class Notification < ActiveRecord::Base; end

form = Integer(form)
post = Integer(post)
result = Receipt.transaction do
  case mode
  when "upsert"
    db = Receipt.connection
    count = db.update(<<~SQL)
      INSERT INTO receipts(id,post_id,body) VALUES (#{form},#{post},#{db.quote(body)})
      ON DUPLICATE KEY UPDATE id=id
    SQL
    next count unless count == 1
  when "insert"
    receipt = Receipt.create_or_find_by!(id: form) do |row|
      row.assign_attributes(post_id: post, body: body)
    end
    next "conflict" unless receipt.post_id == post && receipt.body == body
    next "reuse" unless receipt.previously_new_record?
  else
    abort "unknown receipt mode"
  end

  comment = Comment.create!(receipt_id: form, post_id: post, body: body)
  Notification.create!(comment_id: comment.id)
  count || "created"
end
puts "Active Record #{result}"
