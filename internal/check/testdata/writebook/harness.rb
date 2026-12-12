# One request per line. Keep Rails output separate from the wire protocol.
wire = STDOUT.dup
wire.sync = true
STDOUT.reopen(STDERR)
require_relative "app/config/environment"
require "rack/mock"
require "json"
abort unless Rails.env.test? && ActiveRecord::Base.connection_db_config.database == "storage/db/test.sqlite3"
# Use normal public error pages for guest requests, not local exception reports.
Rails.application.env_config["action_dispatch.show_detailed_exceptions"] = false
ActiveRecord::Migration.verbose = false
load Rails.root.join("db/schema.rb") unless Book.table_exists?

BODY = "Read **this** & that.\n\n<em>Café</em>\n"
unless Book.exists?
  Book.transaction do
    book = Book.create!(title: "Field Notes", published: true)
    book.press(Page.new(body: BODY), title: "Intro")
    book.press(Section.new(body: "One & two\n\n*Part one*"), title: %q{Tom's "A & B" <Notes>})
    book.press(Page.new(body: "Discarded draft."), title: "Discarded Café").trashed!
    Book.create!(title: "Field Notes", published: false).press(Page.new(body: "Private draft."), title: "Intro")
  end
end

def state
  book = Book.find(1)
  page = Leaf.find(1)
  path = ->(leaf) { Rails.application.routes.url_helpers.leafable_slug_path(leaf, format: :md, host: "book.test") }
  { published: book.published?, active: page.active?, paths: {
    page: path.call(page), original: "/1/field-notes/1/intro.md",
    accented: "/1/cafe-notes/1/cafe.md",
    renamed: "/1/new-notes/1/new-intro.md", stale: "/1/old/1/arbitrary.md",
    section: path.call(Leaf.find(2)), trashed: path.call(Leaf.find(3)),
    private: path.call(Leaf.find(4)), cross_book: "/1/#{book.slug}/4/intro.md",
    missing: "/1/#{book.slug}/999/missing.md"
  } }
end

def get(path, tag)
  raise ArgumentError unless %r{\A/[0-9]+/[^/?#]+/[0-9]+/[^/?#]+\.md(?:\?test=1)?\z}.match?(path)
  options = { "HTTP_HOST" => "book.test", "REMOTE_ADDR" => "192.0.2.1" }
  unless tag.nil?
    raise ArgumentError unless %r{\AW/"[0-9a-f]{32}"\z}.match?(tag)
    options["HTTP_IF_NONE_MATCH"] = tag
  end
  response = Rack::MockRequest.new(Rails.application).get("http://book.test#{path}", options)
  if response.status == 304 && (response["content-type"] || response["content-length"])
    raise "unexpected 304 content headers"
  end
  content_type = response["content-type"]
  fields = %w[cache-control expires etag last-modified vary location]
  headers = fields.to_h { |key| [key, response[key]] }.compact
  { headers: headers, status: response.status, content_type: content_type, media_type: content_type&.split(";")&.first,
    body: response.body.force_encoding("UTF-8") }
end

def execute(input)
  op = input.fetch("op")
  raise ArgumentError if input.key?("headers")
  return get(input.fetch("path"), input["tag"]) if op == "get"
  book, page = Book.find(1), Leaf.find(1)
  case op
  when "info"
  when "accent"
    book.update!(title: "Café Notes", slug: "")
    page.edit(leaf_params: { title: "Café" })
  when "rename"
    book.update!(title: "New Notes", slug: "")
    page.edit(leaf_params: { title: "New Intro" })
  when "edit" then page.edit(leafable_params: { body: BODY + "\nA revision." })
  when "unpublish" then book.update!(published: false)
  when "republish" then book.update!(published: true)
  when "trash" then page.trashed!
  when "restore" then page.active!
  when "reset"
    book.update!(title: "Field Notes", slug: "", published: true)
    page.active!
    page.edit(leaf_params: { title: "Intro" }, leafable_params: (page.leafable.markable == BODY ? {} : { body: BODY }))
  else raise ArgumentError
  end
  state
end

STDIN.each_line do |line|
  begin
    wire.puts JSON.generate(execute(JSON.parse(line)))
  rescue StandardError => e
    warn [e.class, *e.backtrace.first(4)].join("\n")
    wire.puts JSON.generate(error: e.class.to_s)
  end
end
