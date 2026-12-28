package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createPositionAssignmentsTable(ctx context.Context) error {
	err := schema.Create(ctx, "position_assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("position_id").Constrained().CascadeOnDelete()
		table.ForeignID("membership_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("assigned_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("assigned_at")
		table.Timestamp("ended_at").Nullable()
		table.Timestamps()

		table.Index("position_id", "assigned_at")
		table.Check("position_assignments_dates_check", "ended_at IS NULL OR ended_at >= assigned_at")
	})
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		CREATE UNIQUE INDEX position_assignments_one_current
		ON position_assignments (position_id)
		WHERE ended_at IS NULL
	`); err != nil {
		return err
	}

	_, err = db.Exec(ctx, `
		CREATE TRIGGER position_assignments_player_only
		BEFORE INSERT ON position_assignments
		WHEN (SELECT role FROM memberships WHERE id = NEW.membership_id) IS NOT 'player'
		BEGIN
			SELECT RAISE(ABORT, 'position_assignments: membership is not a player');
		END
	`)
	return err
}
