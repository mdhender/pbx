package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addGameInstances(ctx context.Context) error {
	for _, table := range []string{
		"game_files",
		"turns",
		"position_assignments",
		"positions",
		"memberships",
		"invitations",
		"games",
	} {
		if err := schema.DropIfExists(ctx, table); err != nil {
			return err
		}
	}

	if err := schema.Create(ctx, "games", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		table.String("status").Default("active")
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Check("games_status_check", "status IN ('active', 'archived')")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "game_instances", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.String("slug")
		table.String("name")
		table.String("status").Default("active")
		table.Boolean("accept_late_orders").Default(false)
		table.BigInteger("quota_bytes").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Unique("game_id", "slug")
		table.Check("game_instances_status_check", "status IN ('active', 'archived')")
		table.Check("game_instances_quota_check", "quota_bytes IS NULL OR quota_bytes > 0")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("game_instance_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("role")
		table.String("status").Default("active")
		table.Timestamp("retired_at").Nullable()
		table.Timestamps()

		table.Check("memberships_role_check", "role IN ('gamemaster', 'player')")
		table.Check("memberships_status_check", "status IN ('active', 'retired')")
		table.Check("memberships_scope_check", "(role = 'gamemaster' AND game_instance_id IS NULL) OR (role = 'player' AND game_instance_id IS NOT NULL)")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		CREATE UNIQUE INDEX memberships_gamemaster_unique
		ON memberships (game_id, user_id)
		WHERE role = 'gamemaster'
	`); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		CREATE UNIQUE INDEX memberships_player_unique
		ON memberships (game_instance_id, user_id)
		WHERE role = 'player'
	`); err != nil {
		return err
	}

	if err := schema.Create(ctx, "positions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_instance_id").Constrained().CascadeOnDelete()
		table.String("identifier")
		table.String("display_name").Nullable()
		table.String("status").Default("active")
		table.Timestamp("retired_at").Nullable()
		table.Timestamps()

		table.Unique("game_instance_id", "identifier")
		table.Check("positions_status_check", "status IN ('active', 'retired')")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "position_assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_instance_id").Constrained().CascadeOnDelete()
		table.ForeignID("position_id").Constrained().CascadeOnDelete()
		table.ForeignID("membership_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("assigned_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("assigned_at")
		table.Timestamp("ended_at").Nullable()
		table.Timestamps()

		table.Index("position_id", "assigned_at")
		table.Check("position_assignments_dates_check", "ended_at IS NULL OR ended_at >= assigned_at")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		CREATE UNIQUE INDEX position_assignments_one_current
		ON position_assignments (position_id)
		WHERE ended_at IS NULL
	`); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		CREATE TRIGGER position_assignments_player_only
		BEFORE INSERT ON position_assignments
		WHEN (SELECT role FROM memberships WHERE id = NEW.membership_id) IS NOT 'player'
		  OR (SELECT game_instance_id FROM memberships WHERE id = NEW.membership_id) IS NOT NEW.game_instance_id
		BEGIN
			SELECT RAISE(ABORT, 'position_assignments: membership is not a player of this game instance');
		END
	`); err != nil {
		return err
	}

	if err := schema.Create(ctx, "turns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_instance_id").Constrained().CascadeOnDelete()
		table.Integer("sequence")
		table.String("label")
		table.String("state").Default("draft")
		table.Timestamp("deadline_at").Nullable()
		table.Timestamp("opened_at").Nullable()
		table.Timestamp("locked_at").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Unique("game_instance_id", "sequence")
		table.Check("turns_state_check", "state IN ('draft', 'open', 'locked', 'published', 'archived')")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		CREATE UNIQUE INDEX turns_one_open_per_instance
		ON turns (game_instance_id)
		WHERE state = 'open'
	`); err != nil {
		return err
	}

	if err := schema.Create(ctx, "game_files", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_instance_id").Constrained().CascadeOnDelete()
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
		table.Index("game_instance_id", "category")
		table.Index("sha256")

		table.Check("game_files_category_check", "category IN ('order', 'private_report', 'shared_report', 'resource', 'gm_working')")
		table.Check("game_files_size_check", "size_bytes >= 0")
		table.Check("game_files_turn_check", "category IN ('resource', 'gm_working') OR turn_id IS NOT NULL")
		table.Check("game_files_resource_turn_check", "category <> 'resource' OR turn_id IS NULL")
		table.Check("game_files_position_check", "(category IN ('order', 'private_report')) = (position_id IS NOT NULL)")
		table.Check("game_files_purged_check", "purged_at IS NULL OR deleted_at IS NOT NULL")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "invitations", func(table *schema.Blueprint) {
		table.ID()
		table.String("token_hash").Unique()
		table.String("email").Index()
		table.String("site_role").Nullable()
		table.BigInteger("game_id").Nullable().Index()
		table.BigInteger("game_instance_id").Nullable().Index()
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
