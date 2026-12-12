class CreateLibrary < ActiveRecord::Migration[8.1]
  def change
    create_table :books do |t|
      t.string :slug, null: false, index: { unique: true }
      t.string :title, null: false
      t.timestamps
    end
    create_table :chapters do |t|
      t.references :book, null: false, foreign_key: true
      t.string :slug, null: false
      t.string :title, null: false
      t.text :body, null: false
      t.boolean :published, null: false, default: false
      t.timestamps
      t.index [:book_id, :slug], unique: true
    end
    create_table :subscriptions do |t|
      t.string :plan, null: false
      t.timestamps
    end
  end
end
