package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_27_000001_add_pbx_columns_to_users_table", Run: addPbxColumnsToUsersTable},
	{Name: "2026_12_27_000002_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
	{Name: "2026_12_27_000003_create_invitations_table", Run: createInvitationsTable},
	{Name: "2026_12_27_000004_create_audit_events_table", Run: createAuditEventsTable},
	{Name: "2026_12_27_000005_create_site_settings_table", Run: createSiteSettingsTable},
	{Name: "2026_12_27_000006_create_games_table", Run: createGamesTable},
	{Name: "2026_12_27_000007_create_memberships_table", Run: createMembershipsTable},
	{Name: "2026_12_27_000008_create_positions_table", Run: createPositionsTable},
	{Name: "2026_12_27_000009_create_position_assignments_table", Run: createPositionAssignmentsTable},
	{Name: "2026_12_27_000010_create_turns_table", Run: createTurnsTable},
	{Name: "2026_12_27_000011_create_game_files_table", Run: createGameFilesTable},
	{Name: "2026_12_27_000012_add_game_instances", Run: addGameInstances},
}
