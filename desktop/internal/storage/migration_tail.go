package storage

import "database/sql"

func runTailMigrations(db *sql.DB) error {
	if err := alignOmniPreviewVersions(db); err != nil {
		return err
	}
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
		// 预览版 v37、v38 顺移到 v42、v43。v39 的提案外键依赖运行表，按依赖顺序建表。
		{mailChatVersion, migrateMailChat},
		{omniRunsVersion, migrateOmniRuns},
		{omniAutomationVersion, migrateOmniAutomation},
		{workflowVersion, migrateWorkflows},
		{automationEditsVersion, migrateAutomationEdits},
		{automationSchemaRepairVersion, migrateAutomationSchemaRepair},
		{previewSchemaRepairVersion, migratePreviewSchemaRepair},
		{folderCountRepairVersion, migrateFolderCountRepair},
		{enterpriseSourceVersion, migrateEnterpriseSource},
		{imapBodyRetriesVersion, migrateIMAPBodyRetries},
		{senderGroupsVersion, migrateSenderGroups},
		{omniUploadsVersion, migrateOmniUploads},
		{agentTurnAttachmentsVersion, migrateAgentTurnAttachments},
		{automationExecutionVersion, migrateAutomationExecution},
		{automationRevisionVersion, migrateAutomationRevision},
		{approvalVersion, migrateApprovalVersion},
		{importFoldersVersion, migrateImportFolders},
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
