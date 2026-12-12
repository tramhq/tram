class CreateArchive < ActiveRecord::Migration[8.1]
  def change
    create_table :authors, id: :integer do |t|
      t.string :name, null: false
      t.timestamps
    end

    create_table :posts do |t|
      t.references :author, type: :integer, null: false, foreign_key: true
      t.string :slug, null: false, index: { unique: true }
      t.string :title, null: false
      t.text :body, null: false
      t.boolean :published, null: false, default: false
      t.integer :lock_version, null: false, default: 0
      t.timestamps
    end

    create_table :comments do |t|
      t.references :post, null: false, foreign_key: true
      t.text :body, null: false
      t.timestamps
    end
  end
end
