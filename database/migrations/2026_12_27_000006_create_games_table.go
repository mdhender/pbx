package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGamesTable(ctx context.Context) error {
	return schema.Create(ctx, "games", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		table.String("status").Default("active")
		table.Boolean("accept_late_orders").Default(false)
		table.BigInteger("quota_bytes").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Check("games_status_check", "status IN ('active', 'archived')")
		table.Check("games_quota_check", "quota_bytes IS NULL OR quota_bytes > 0")
	})
}
