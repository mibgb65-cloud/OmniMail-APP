package storage

import "database/sql"

// 交叉升级时 37、38 可能分别来自联系人与 Omni 分支。按实际表结构独立识别，
// 在同一条语句内搬移预览版登记号，保留原应用时间。
func alignOmniPreviewVersions(db *sql.DB) error {
	if !hasMigrationVersion(db, contactGroupsNormalizeVersion) {
		return nil
	}
	var oldAliases bool
	err := db.QueryRow(`SELECT EXISTS (
  SELECT 1 FROM pragma_index_list('contact_aliases') AS i, pragma_index_xinfo(i.name) AS x
  WHERE i.origin='pk' AND x.name='email' AND x.coll='NOCASE' COLLATE NOCASE
 )`).Scan(&oldAliases)
	if err != nil {
		return err
	}
	if hasMigrationVersion(db, omniRunsVersion) && hasMigrationVersion(db, mailChatVersion) {
		// 部分空间已将上游 v37 和预览版 v38 一起登记为联系人升级，需要补做别名重建。
		if oldAliases && hasMigrationVersion(db, contactAliasesIdentityVersion) {
			return migrateContactAliasesIdentity(db)
		}
		return nil
	}
	_, err = db.Exec(`UPDATE schema_migrations SET version=CASE version WHEN 37 THEN :archive ELSE :runs END
 WHERE (version=37 AND EXISTS (SELECT 1 FROM sqlite_master WHERE type='table' AND name='ai_chat_archive')
        AND NOT EXISTS (SELECT 1 FROM schema_migrations WHERE version=:archive))
    OR (version=38 AND :old AND EXISTS (SELECT 1 FROM sqlite_master WHERE type='table' AND name='omni_runs')
        AND NOT EXISTS (SELECT 1 FROM schema_migrations WHERE version=:runs))`,
		sql.Named("archive", mailChatVersion), sql.Named("runs", omniRunsVersion), sql.Named("old", oldAliases))
	return err
}
