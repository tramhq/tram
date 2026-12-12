class CreateTitleChanges < ActiveRecord::Migration[8.1]
  def change
    create_table :title_changes, primary_key: [:post_id, :revision] do |t|
      t.references :post, null: false, foreign_key: true, index: false
      t.integer :revision, null: false
      t.references :author, type: :integer, null: false, foreign_key: true, index: false
      t.string :old_title, null: false
      t.string :new_title, null: false
    end
  end
end
