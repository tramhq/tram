class AddMembersOnlyToChapters < ActiveRecord::Migration[8.1]
  def change
    add_column :chapters, :members_only, :boolean, null: false, default: false
  end
end
