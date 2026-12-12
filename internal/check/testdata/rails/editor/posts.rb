require "rails"
require "active_record"
require "action_controller"
require "json"

ActiveRecord.default_timezone = :utc
if ENV["PGPASSFILE"]
  ActiveRecord::Base.establish_connection(adapter: "postgresql", host: "/sock", database: "library", username: "rails")
else
  ActiveRecord::Base.establish_connection(adapter: "sqlite3", database: "db/library.sqlite3")
end

class Author < ActiveRecord::Base; end
class Comment < ActiveRecord::Base; end

class Post < ActiveRecord::Base
  belongs_to :author
  validates :title, presence: true

  def self.correct(actor_id:, id:, lock_version:, title:)
    post = find_by(id: id, author_id: actor_id)
    return :missing unless post

    post.update(title: title, lock_version: lock_version) ? :saved : :invalid
  rescue ActiveRecord::StaleObjectError
    :stale
  end
end

class PostsController < ActionController::Base
  def show
    post = Post.find_by(id: params[:id], published: true)
    return render plain: "Not found", status: :not_found unless post

    render plain: post.title
  end
end

Routes = ActionDispatch::Routing::RouteSet.new
Routes.draw { get "/posts/:id", to: PostsController.action(:show) }

def seed
  ActiveRecord::Migration.verbose = false
  ActiveRecord::MigrationContext.new(File.join(__dir__, "migrate")).migrate
  first = Author.create!(name: "Lee")
  second = Author.create!(name: "Jo")
  post = Post.create!(author: first, title: "Fog & Ferrys", slug: "ferry", body: "At 6 < 7, board at the old quay.",
                      published: true, lock_version: 3,
                      created_at: Time.utc(2018, 1, 6, 0, 0, 0, 123456),
                      updated_at: Time.utc(2021, 2, 3, 4, 5, 6, 123456))
  Comment.create!(post_id: post.id, body: "The return trip was lovely.")
  Post.create!(author: first, title: "Storm", slug: "storm", body: "Draft notes",
               lock_version: 4, created_at: Time.utc(2019, 1, 7))
  Post.create!(author: second, title: "Valley Ferry", slug: "valley", body: "Across the valley",
               published: true, lock_version: 6, created_at: Time.utc(2018, 6, 12))
  nil
end

# A trusted local harness supplies the actor. Only "correct" represents the feature.
def run(action, data)
  case action
  when "seed"
    seed
  when "correct"
    Post.correct(actor_id: data.fetch("actor_id"), id: data.fetch("id"),
                 lock_version: data.fetch("lock_version"), title: data.fetch("title"))
  when "transfer"
    Post.find(data.fetch("id")).update!(author_id: data.fetch("author_id"))
    nil
  when "get"
    response = Rack::MockRequest.new(Routes).get(data.fetch("path"))
    [response.status, response.body]
  when "read"
    Post.find(data.fetch("id")).attributes.transform_values { |v| v.is_a?(Time) ? v.utc.iso8601(6) : v }
  else
    raise "unknown action"
  end
end

STDOUT.sync = true
STDIN.each_line { |line| puts JSON.generate(run(*JSON.parse(line))) }
