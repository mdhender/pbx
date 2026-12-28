package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createTurnsTable(ctx context.Context) error {
	err := schema.Create(ctx, "turns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.Integer("sequence")
		table.String("label")
		table.String("state").Default("draft")
		table.Timestamp("deadline_at").Nullable()
		table.Timestamp("opened_at").Nullable()
		table.Timestamp("locked_at").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Unique("game_id", "sequence")
		table.Check("turns_state_check", "state IN ('draft', 'open', 'locked', 'published', 'archived')")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `
		CREATE UNIQUE INDEX turns_one_open_per_game
		ON turns (game_id)
		WHERE state = 'open'
	`)
	return err
}
