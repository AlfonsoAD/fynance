package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_24_000001_create_ledger_tables", Run: createLedgerTables},
	{Name: "2026_12_24_000002_create_membership_tables", Run: createMembershipTables},
	{Name: "2026_12_24_000003_create_card_tables", Run: createCardTables},
	{Name: "2026_12_24_000004_create_budget_tables", Run: createBudgetTables},
	{Name: "2026_12_24_000005_create_contribution_tables", Run: createContributionTables},
	{Name: "2026_12_24_000006_create_bill_tables", Run: createBillTables},
	{Name: "2026_12_24_000007_create_reconciliations_table", Run: createReconciliationsTable},
	{Name: "2026_12_24_000008_create_audit_events_table", Run: createAuditEventsTable},
	{Name: "2026_12_24_000009_create_concept_tables", Run: createConceptTables},
	{Name: "2026_12_24_000010_create_goal_tables", Run: createGoalTables},
	{Name: "2026_12_24_000011_extend_goal_entries", Run: extendGoalEntries},
	{Name: "2026_12_24_000012_create_debt_tables", Run: createDebtTables},
	{Name: "2026_12_29_000013_create_chore_tables", Run: createChoreTables},
	{Name: "2026_12_29_000014_create_two_factor_table", Run: createTwoFactorTable},
	{Name: "2026_12_29_000015_create_notification_tables", Run: createNotificationTables},
}
