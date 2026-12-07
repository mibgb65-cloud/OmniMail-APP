package config

// IsValidOfflineRetentionDays 校验离线历史同步窗口天数；0 表示全部历史邮件。
func IsValidOfflineRetentionDays(days int) bool {
	switch days {
	case 0, 30, 90, 180, 365:
		return true
	default:
		return false
	}
}
