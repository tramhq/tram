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
  before_action do
    response.set_header("X-Library-App", "Rails")
    response.set_header("Cache-Control", "no-store")
  end
end

class BooksController < LibraryController
  def show
    @book = Book.find_by!(slug: params[:slug])
    render inline: "<title><%= @book.title %></title><h1><%= @book.title %></h1>"
  end
end

class ChaptersController < LibraryController
  # The fixture switches policy in the same Rack process. The cookie is synthetic.
  class_attribute :restricted_release, default: false

  def show
    @book = Book.find_by!(slug: params[:book_slug])
    visible = @book.chapters.where(published: true)
    if restricted_release && request.cookies["library"] != "member"
      visible = visible.where(members_only: false)
    end
    @chapter = visible.find_by!(slug: params[:slug])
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
  media_type = type.split(";").first
  return {status: status, type: media_type, body: body.strip} unless status == 200
  html = Nokogiri::HTML5(body)
  {status: status, type: media_type,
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
    ActiveRecord::MigrationContext.new("migrate").migrate(20191003091500)
    Subscription.create!(plan: "archive")
    book = Book.create!(slug: "coast", title: "Coast & Sound")
    book.chapters.create!(slug: "ferry", title: "Fog & Ferries", body: 'At 6 < 7, the bell rings twice & the sign says "Board".', published: true)
    book.chapters.create!(slug: "storm", title: "PRIVATE draft", body: "Unreleased weather notes")
    book.chapters.create!(slug: "bay", title: "Bay", body: "Low tide", published: true)
    hill = Book.create!(slug: "hills", title: "Hill Walks")
    hill.chapters.create!(slug: "summit", title: "Summit", body: "Only in Hill Walks", published: true)
    hill.chapters.create!(slug: "ferry", title: "Valley Ferry", body: "Across the valley", published: true)
  when "upgrade"
    ActiveRecord::MigrationContext.new("migrate").migrate
    Chapter.reset_column_information
    ChaptersController.restricted_release = true
  when "edit", "withdraw", "publish", "restrict", "reopen"
    chapter = Book.find_by!(slug: "coast").chapters.find_by!(slug: "ferry")
    if action == "restrict"
      chapter.update!(members_only: true, title: "Club timetable", body: "Private sailing at noon")
    elsif action == "reopen"
      chapter.update!(members_only: false, title: "Fog & Ferries", body: 'Rails revised this <em>literally</em> & kept "quotes".')
    elsif action == "edit"
      chapter.update!(body: 'Rails revised this <em>literally</em> & kept "quotes".')
    else
      chapter.update!(published: action == "publish")
    end
  when "get"
    page = request.get(data.fetch("path"), data.fetch("headers"))
    result = [page.status, page["content-type"], page.body, page["x-library-app"], page["cache-control"]]
  when "compare"
    old = request.get(data.fetch("path"), data.fetch("headers"))
    result = [observed(old.status, old["content-type"], old.body), observed(*data.fetch("response"))]
  else
    raise "unknown action"
  end
  puts JSON.generate(result)
end
