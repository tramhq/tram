socket, action = ARGV
abort "expected the disposable MySQL socket" unless socket && File.socket?(socket)
%w[railties activerecord actionpack].each { |name| gem name, "8.1.4.1" }
require "rails"
require "active_record"
require "action_controller"
require "mysql2"
require "json"

ActiveRecord::Base.establish_connection(adapter: "mysql2", host: "localhost", socket: socket,
                                        database: "tram_test", username: "editor", encoding: "utf8mb4")
class Invoice < ActiveRecord::Base; end
class Notification < ActiveRecord::Base; end

class InvoicesController < ActionController::Base
  def show
    invoice = Invoice.find_by(account_id: request.env.fetch("test.account"), id: params[:id])
    return head :not_found unless invoice

    render plain: [invoice.account_id, invoice.id, invoice.amount_cents, invoice.status].join("/")
  end
end

routes = ActionDispatch::Routing::RouteSet.new
routes.draw { get "/invoices/:id", to: InvoicesController.action(:show) }
http = Rack::MockRequest.new(routes)

max = 2**63 - 1
case action
when "signed", "unsigned", "auto"
  unsigned = action != "signed"
  auto = action == "auto"
  ActiveRecord::Schema.verbose = false
  ActiveRecord::Schema.define do
    create_table :invoices, force: true, id: unsigned ? false : :primary_key do |t|
      t.bigint :id, unsigned: true, primary_key: true, auto_increment: auto if unsigned
      t.bigint :account_id, null: false
      t.bigint :amount_cents, null: false
      t.string :status, null: false
    end
    if auto
      create_table :notifications, id: false do |t|
        t.string :invoice_id, limit: 20, primary_key: true
      end
    end
  end
  (1..40).each { |id| Invoice.create!(id: id, account_id: 1, amount_cents: 999 + id, status: "paid") }
  Invoice.create!(id: 100, account_id: 2, amount_cents: 55, status: "open")
  Invoice.create!(id: max, account_id: 1, amount_cents: 1040, status: "paid")
when "create"
  Invoice.transaction do
    invoice = Invoice.create!(account_id: 1, amount_cents: 1042, status: "paid")
    Notification.create!(invoice_id: invoice.id.to_s)
  end
when "extend"
  (1..20).each do |n|
    Invoice.create!(id: max + n, account_id: 1, amount_cents: 1040 + n, status: n == 1 ? "refunded" : "paid")
  end
  Invoice.create!(id: 2**64 - 2, account_id: 2, amount_cents: 56, status: "open")
  Invoice.create!(id: 2**64 - 1, account_id: 1, amount_cents: 1061, status: "paid")
when "read"
  # Return to Rails without seeding again.
else
  abort "unknown action"
end

links = []
[1, 2].each do |account|
  invoices = Invoice.where(account_id: account).order(id: :desc)
  page = invoices.limit(21).to_a
  loop do
    page.first(20).each do |invoice|
      path = "/invoices/#{invoice.id}"
      response = http.get(path, "test.account" => account)
      raise "#{path}: #{response.status}" unless response.status == 200
      raise "other account read #{path}" unless http.get(path, "test.account" => 3 - account).status == 404
      links << [path, response.body]
    end
    break if page.size <= 20
    page = invoices.where("id < ?", page[19].id).limit(21).to_a
  end
end
puts JSON.generate(links)
