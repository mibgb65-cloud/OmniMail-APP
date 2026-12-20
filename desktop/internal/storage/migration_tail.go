package storage

import "database/sql"

func runTailMigrations(db *sql.DB) error {
	tailMigrations := []struct {
		ver int
		fn  func(*sql.DB) error
	}{
		{accountProxyMigrationVersion, migrateAccountProxy},
		{calendarHubMigrationVersion, migrateCalendarHubAfterProxy},
		{agentHarnessMigrationVersion, migrateAgentHarness},
		{accountSizeCoverMigrationVersion, migrateAccountSizeCoverIndexes},
		{mailImportMigrationVersion, migrateMailImportIndexes},
		{signatureHTMLMigrationVersion, migrateAccountSignatureHTML},
		{calendarTodoVersion, migrateCalendarTodo},
		{contactGroupsVersion, migrateContactGroups},
		{agentActivityVersion, migrateAgentActivity},
		{agentAutomationsVersion, migrateAgentAutomations},
		{imapFoldersVersion, migrateIMAPFolders},
		{mailWorkflowsVersion, migrateMailWorkflows},
		{enterpriseDirectoryVersion, migrateEnterpriseDirectory},
		{mailCountsVersion, migrateMailCounts},
		{inviteScheduleVersion, migrateInviteSchedule},
		{pstImportVersion, migratePSTImport},
		{enterpriseMembersAliasesVersion, migrateEnterpriseMembersAliases},
		{automationProposalsVersion, migrateAutomationProposals},
		{contactSyncVersion, migrateContactSync},
		{contactGroupsNormalizeVersion, migrateContactGroupsNormalize},
		{contactAliasesIdentityVersion, migrateContactAliasesIdentity},
	}
	for _, m := range tailMigrations {
		if !hasMigrationVersion(db, m.ver) {
			if err := m.fn(db); err != nil {
				return err
			}
		}
	}
	return nil
}
