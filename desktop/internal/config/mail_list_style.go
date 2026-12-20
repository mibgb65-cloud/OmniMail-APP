package config

const (
	ThreadNewestFirst     = "desc"
	ThreadOldestFirst     = "asc"
	CornerRadiusSmall     = "small"
	CornerRadiusMedium    = "medium"
	CornerRadiusLarge     = "large"
	SpamTrashAfterArchive = "archive"
	SpamTrashAtBottom     = "bottom"
	MailListStyleCard     = "card"
	MailListStyleDivider  = "divider"
	ComposeDisplayPane    = "pane"
	ComposeDisplayPopup   = "popup"
)

func IsValidMailListStyle(style string) bool {
	return style == MailListStyleCard || style == MailListStyleDivider
}

func applyAppearancePatch(out *AppSettings, p AppSettingsPatch) {
	if v := p.ComposeDisplayMode; v != nil && (*v == ComposeDisplayPane || *v == ComposeDisplayPopup) {
		out.ComposeDisplayMode = *v
	}
	if p.MailListStyle != nil && IsValidMailListStyle(*p.MailListStyle) {
		out.MailListStyle = *p.MailListStyle
	}
	if v := p.SpamTrashPosition; v != nil && validSpamTrashPosition(*v) {
		out.SpamTrashPosition = *v
	}
	if v := p.CornerRadius; v != nil && validCornerRadius(*v) {
		out.CornerRadius = *v
	}
	if v := p.ThreadOrder; v != nil && (*v == ThreadNewestFirst || *v == ThreadOldestFirst) {
		out.ThreadOrder = *v
	}
	normalizeAppearance(out)
}

func validSpamTrashPosition(position string) bool {
	return position == SpamTrashAfterArchive || position == SpamTrashAtBottom
}

func validCornerRadius(value string) bool {
	return value == CornerRadiusSmall || value == CornerRadiusMedium || value == CornerRadiusLarge
}

func normalizeAppearance(s *AppSettings) {
	if s.ComposeDisplayMode != ComposeDisplayPopup {
		s.ComposeDisplayMode = ComposeDisplayPane
	}
	if s.ThreadOrder != ThreadOldestFirst {
		s.ThreadOrder = ThreadNewestFirst
	}
	if !validSpamTrashPosition(s.SpamTrashPosition) {
		s.SpamTrashPosition = SpamTrashAfterArchive
	}
	if !validCornerRadius(s.CornerRadius) {
		s.CornerRadius = CornerRadiusMedium
	}
	if !IsValidMailListStyle(s.MailListStyle) {
		s.MailListStyle = MailListStyleCard
	}
}
