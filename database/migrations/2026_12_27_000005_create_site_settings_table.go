package migrations

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createSiteSettingsTable(ctx context.Context) error {
	err := schema.Create(ctx, "site_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("site_name").Default("PBeM Exchange")
		table.Integer("invitation_lifetime_days").Default(7)
		table.Integer("reset_lifetime_minutes").Default(60)
		table.BigInteger("max_upload_bytes").Default(10485760)
		table.BigInteger("default_game_quota_bytes").Default(5368709120)
		table.Integer("deleted_file_retention_days").Default(30)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	return db.Table("site_settings").Insert(ctx, db.Values{
		"id":                          1,
		"site_name":                   "PBeM Exchange",
		"invitation_lifetime_days":    7,
		"reset_lifetime_minutes":      60,
		"max_upload_bytes":            10485760,
		"default_game_quota_bytes":    5368709120,
		"deleted_file_retention_days": 30,
		"created_at":                  now,
		"updated_at":                  now,
	})
}
