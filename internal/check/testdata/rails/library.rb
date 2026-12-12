require "rails"
require "active_record"
require "action_controller"
require "nokogiri"

if ENV["PGPASSFILE"]
  ActiveRecord::Base.establish_connection(adapter: "postgresql", host: "/sock", database: "library", username: "rails")
else
  ActiveRecord::Base.establish_connection(adapter: "sqlite3", database: "db/library.sqlite3")
end
class Subscription < ActiveRecord::Base; end
class Book < ActiveRecord::Base
  has_many :chapters
end
class Chapter < ActiveRecord::Base
  belongs_to :book
end

class LibraryController < ActionController::Base
  before_action { response.set_header("X-Library-App", "Rails") }
end

class BooksController < LibraryController
  def show
    @book = Book.find_by!(slug: params[:slug])
    render inline: "<title><%= @book.title %></title><h1><%= @book.title %></h1>"
  end
end

class ChaptersController < LibraryController
  def show
    @book = Book.find_by!(slug: params[:book_slug])
    @chapter = @book.chapters.find_by!(slug: params[:slug], published: true)
    render inline: <<~ERB
      <!doctype html>
      <html><head><title><%= @chapter.title %> | <%= @book.title %></title></head>
      <body><h1><%= @chapter.title %></h1>
      <p><%= @chapter.body %></p>
      <a href="/books/<%= @book.slug %>"><%= @book.title %></a></body></html>
    ERB
  rescue ActiveRecord::RecordNotFound
    render plain: "Not found", status: :not_found
  end
end
Routes = ActionDispatch::Routing::RouteSet.new
Routes.draw do
  get "/books/:slug", to: BooksController.action(:show)
  get "/books/:book_slug/chapters/:slug", to: ChaptersController.action(:show)
end

def observed(status, type, body)
  return {status: status, body: body.strip} unless status == 200
  html = Nokogiri::HTML5(body)
  {status: status, type: type.split(";").first,
   title: html.at_css("title")&.text, heading: html.at_css("h1")&.text,
   text: html.at_css("p")&.text, link: html.at_css("a")&.text,
   href: html.at_css("a")&.[]("href")}
end

request = Rack::MockRequest.new(Routes)
STDOUT.sync = true
STDIN.each_line do |line|
  action, data = JSON.parse(line)
  result = nil
  case action
  when "reset"
    ActiveRecord::Migration.verbose = false
    ActiveRecord::MigrationContext.new("migrate").migrate
    Subscription.create!(plan: "archive")
    book = Book.create!(slug: "coast", title: "Coast & Sound")
    book.chapters.create!(slug: "ferry", title: "Fog & Ferries", body: 'At 6 < 7, the bell rings twice & the sign says "Board".', published: true)
    book.chapters.create!(slug: "storm", title: "PRIVATE draft", body: "Unreleased weather notes")
    hill = Book.create!(slug: "hills", title: "Hill Walks")
    hill.chapters.create!(slug: "summit", title: "Summit", body: "Only in Hill Walks", published: true)
    hill.chapters.create!(slug: "ferry", title: "Valley Ferry", body: "Across the valley", published: true)
  when "edit", "withdraw", "publish"
    chapter = Book.find_by!(slug: "coast").chapters.find_by!(slug: "ferry")
    if action == "edit"
      chapter.update!(body: 'Rails revised this <em>literally</em> & kept "quotes".')
    else
      chapter.update!(published: action == "publish")
    end
  when "get"
    page = request.get(data)
    result = [page.status, page["content-type"], page.body, page["x-library-app"]]
  when "compare"
    old = request.get(data.fetch("path"))
    result = [observed(old.status, old["content-type"], old.body), observed(*data.fetch("response"))]
  else
    raise "unknown action"
  end
  puts JSON.generate(result)
end
