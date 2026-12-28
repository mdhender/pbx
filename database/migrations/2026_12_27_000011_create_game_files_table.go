package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGameFilesTable(ctx context.Context) error {
	return schema.Create(ctx, "game_files", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("turn_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("position_id").Nullable().Constrained().CascadeOnDelete()
		table.String("category")
		table.ForeignID("uploaded_by").References("users").RestrictOnDelete()
		table.String("storage_key").Unique()
		table.String("original_name")
		table.String("content_type")
		table.BigInteger("size_bytes")
		table.Char("sha256").Length(64)
		table.Integer("version").Default(1)
		table.ForeignID("replaces_file_id").Nullable().References("game_files").NullOnDelete()
		table.Timestamp("published_at").Nullable()
		table.Boolean("present_at_lock").Default(false)
		table.Timestamp("hidden_at").Nullable()
		table.Timestamp("deleted_at").Nullable()
		table.Timestamp("purged_at").Nullable()
		table.Timestamps()

		table.Index("turn_id", "category")
		table.Index("position_id", "turn_id")
		table.Index("game_id", "category")
		table.Index("sha256")

		table.Check("game_files_category_check", "category IN ('order', 'private_report', 'shared_report', 'resource', 'gm_working')")
		table.Check("game_files_size_check", "size_bytes >= 0")
		table.Check("game_files_turn_check", "category IN ('resource', 'gm_working') OR turn_id IS NOT NULL")
		table.Check("game_files_resource_turn_check", "category <> 'resource' OR turn_id IS NULL")
		table.Check("game_files_position_check", "(category IN ('order', 'private_report')) = (position_id IS NOT NULL)")
		table.Check("game_files_purged_check", "purged_at IS NULL OR deleted_at IS NOT NULL")
	})
}
