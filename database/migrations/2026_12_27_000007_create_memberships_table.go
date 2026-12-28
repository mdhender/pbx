package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMembershipsTable(ctx context.Context) error {
	return schema.Create(ctx, "memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("role")
		table.String("status").Default("active")
		table.Timestamp("retired_at").Nullable()
		table.Timestamps()

		table.Unique("game_id", "user_id", "role")
		table.Check("memberships_role_check", "role IN ('gamemaster', 'player')")
		table.Check("memberships_status_check", "status IN ('active', 'retired')")
	})
}
