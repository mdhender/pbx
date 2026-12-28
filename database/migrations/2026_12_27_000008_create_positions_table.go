package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPositionsTable(ctx context.Context) error {
	return schema.Create(ctx, "positions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.String("identifier")
		table.String("display_name").Nullable()
		table.String("status").Default("active")
		table.Timestamp("retired_at").Nullable()
		table.Timestamps()

		table.Unique("game_id", "identifier")
		table.Check("positions_status_check", "status IN ('active', 'retired')")
	})
}
