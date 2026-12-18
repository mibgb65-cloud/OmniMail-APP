package syncer

import (
	"database/sql"
	"encoding/json"

	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
)

// MoveMessagesTx 供手动移动和「立即执行规则」复用。整批检查通过后同时提交位置和远端操作。
func MoveMessagesTx(tx *sql.Tx, ids []string, target string) ([]string, error) {
	custom := mailfolders.IsCustom(target)
	if !custom && !mailfolders.IsStandardTarget(target) {
		return nil, apperr.New(apperr.CodeInvalidInput, "请选择有效的目标文件夹")
	}
	if len(ids) == 0 {
		return nil, nil
	}
	raw, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(`SELECT account_id,COUNT(*),SUM(CASE WHEN `+hasIMAPBinding+` THEN 1 ELSE 0 END)
 FROM messages WHERE id IN (SELECT value FROM json_each(?)) GROUP BY account_id`, string(raw))
	if err != nil {
		return nil, err
	}
	var accounts []string
	var remoteCount int
	for rows.Next() {
		var account string
		var total, remote int
		if err = rows.Scan(&account, &total, &remote); err != nil {
			rows.Close()
			return nil, err
		}
		accounts = append(accounts, account)
		remoteCount += remote
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if custom {
		if len(accounts) != 1 || remoteCount != len(ids) {
			return nil, apperr.New(apperr.CodeInvalidInput, "请仅选择同一邮箱中已同步的邮件")
		}
		if err = mailfolders.CheckTarget(tx, accounts[0], target); err != nil {
			return nil, err
		}
	}
	if _, err = tx.Exec(`UPDATE messages SET folder=?,snooze_until=0 WHERE id IN (SELECT value FROM json_each(?))`, target, string(raw)); err != nil {
		return nil, err
	}
	if err = enqueueMessageOps(tx, ids, "move", target); err != nil {
		return nil, err
	}
	refreshThreadsByMailIDs(tx, ids)
	return accounts, nil
}
