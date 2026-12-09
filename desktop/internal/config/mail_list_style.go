package config

const (
	MailListStyleCard    = "card"
	MailListStyleDivider = "divider"
)

func IsValidMailListStyle(style string) bool {
	return style == MailListStyleCard || style == MailListStyleDivider
}

func applyMailListStylePatch(out *AppSettings, p AppSettingsPatch) {
	if p.MailListStyle != nil && IsValidMailListStyle(*p.MailListStyle) {
		out.MailListStyle = *p.MailListStyle
	}
	if !IsValidMailListStyle(out.MailListStyle) {
		out.MailListStyle = MailListStyleCard
	}
}
