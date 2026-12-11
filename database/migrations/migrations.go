package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_000001_create_workspaces_table", Run: createWorkspacesTable},
	{Name: "2026_12_05_000002_create_files_table", Run: createFilesTable},
	{Name: "2026_12_05_000003_create_chunks_table", Run: createChunksTable},
	{Name: "2026_12_11_000001_create_ask_conversations_table", Run: createAskConversationsTable},
	{Name: "2026_12_11_000002_create_ask_messages_table", Run: createAskMessagesTable},
}
