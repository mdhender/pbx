package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvitationsTable(ctx context.Context) error {
	return schema.Create(ctx, "invitations", func(table *schema.Blueprint) {
		table.ID()
		table.String("token_hash").Unique()
		table.String("email").Index()
		table.String("site_role").Nullable()
		table.BigInteger("game_id").Nullable().Index()
		table.String("role").Nullable()
		table.BigInteger("position_id").Nullable()
		table.ForeignID("invited_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("expires_at")
		table.Timestamp("accepted_at").Nullable()
		table.ForeignID("accepted_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()
	})
}
