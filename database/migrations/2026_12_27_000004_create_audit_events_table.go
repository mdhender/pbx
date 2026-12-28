package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_events", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamp("occurred_at").Index()
		table.ForeignID("actor_user_id").Nullable().References("users").NullOnDelete()
		table.BigInteger("game_id").Nullable().Index()
		table.String("action").Index()
		table.String("subject_type").Nullable()
		table.BigInteger("subject_id").Nullable()
		table.Text("detail").Nullable()

		table.Index("actor_user_id", "occurred_at")
		table.Index("game_id", "occurred_at")
	})
}
