package config

import "time"

func defaultAutoReply(now time.Time) AutoReplyConfig {
	return AutoReplyConfig{
		AccountID:                 "all",
		StartTime:                 now.Format("2006-01-02"),
		EndTime:                   now.AddDate(0, 0, 3).Format("2006-01-02"),
		ContactsAndSameDomainOnly: true,
		LimitOncePer4Days:         true,
	}
}
