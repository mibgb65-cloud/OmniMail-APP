package events

const MailFiled = "omnimail:mail:filed"

type MailFiledPayload struct {
	OpenMailIntent
	Count      int    `json:"count"`
	AccountTag string `json:"accountTag"`
	FolderName string `json:"folderName"`
}

// OpenMailIntent 仅传递本地不透明标识；不包含可显示的邮件信息。
type OpenMailIntent struct {
	ProfileID string `json:"profileId"`
	AccountID string `json:"accountId"`
	MailID    string `json:"mailId"`
}

func (t OpenMailIntent) Valid() bool {
	return validLocalID(t.ProfileID) && validLocalID(t.AccountID) && validLocalID(t.MailID)
}

func validLocalID(value string) bool {
	if len(value) == 0 || len(value) > 128 {
		return false
	}
	for _, c := range value {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}
