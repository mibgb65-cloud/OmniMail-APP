package mailproto

import (
	"net/url"
	"strings"

	"github.com/emersion/go-ical"
)

func propText(props ical.Props, name string) string {
	p := props.Get(name)
	if p == nil {
		return ""
	}
	t, err := p.Text()
	if err != nil {
		return strings.TrimSpace(p.Value)
	}
	return strings.TrimSpace(t)
}

func extractMeetingURL(text string, allowOtherHosts bool) string {
	var fallback string
	for _, raw := range reMeetingURL.FindAllString(text, 100) {
		raw = strings.TrimRight(raw, ".,;]}，。；）")
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" || u.User != nil || len(raw) > 2048 {
			continue
		}
		host := strings.ToLower(u.Hostname())
		for _, domain := range []string{"zoom.us", "teams.microsoft.com", "teams.live.com", "meet.google.com",
			"meeting.tencent.com", "vc.feishu.cn", "vc.larksuite.com", "webex.com"} {
			if host == domain || strings.HasSuffix(host, "."+domain) {
				return raw
			}
		}
		if fallback == "" && allowOtherHosts {
			fallback = raw
		}
	}
	return fallback
}

func parseAttendeesAndOrganizer(ev ical.Event, selfEmail string) (string, string, []CalendarAttendee, string) {
	attendees := []CalendarAttendee{}
	var orgEmail, orgName string
	selfRSVP := "pending"
	cleanMailto := func(v string) string {
		u, err := url.Parse(strings.TrimSpace(v))
		if err != nil || !strings.EqualFold(u.Scheme, "mailto") {
			return ""
		}
		addr, err := url.PathUnescape(u.Opaque)
		if err != nil {
			return ""
		}
		addr, _ = calendarMailbox(addr)
		return strings.ToLower(addr)
	}

	if org := ev.Props.Get(ical.PropOrganizer); org != nil {
		orgEmail = cleanMailto(org.Value)
		orgName = org.Params.Get(ical.ParamCommonName)
		if orgName == "" {
			orgName = orgEmail
		}
		if orgEmail != "" {
			attendees = append(attendees, CalendarAttendee{
				Name: orgName, Email: orgEmail, Role: "发起人", Status: "organizer",
			})
			if strings.EqualFold(orgEmail, selfEmail) {
				selfRSVP = "organizer"
			}
		}
	}

	for _, p := range ev.Props.Values(ical.PropAttendee) {
		addr := cleanMailto(p.Value)
		if addr == "" || strings.EqualFold(addr, orgEmail) || len(attendees) >= 501 {
			continue
		}
		cn := p.Params.Get(ical.ParamCommonName)
		if cn == "" {
			cn = addr
		}
		partStat := strings.ToUpper(p.Params.Get(ical.ParamParticipationStatus))
		st := "pending"
		switch partStat {
		case "ACCEPTED":
			st = "accepted"
		case "TENTATIVE":
			st = "tentative"
		case "DECLINED":
			st = "declined"
		}
		if selfEmail != "" && strings.EqualFold(addr, selfEmail) {
			selfRSVP = st
		}
		attendees = append(attendees, CalendarAttendee{
			Name: cn, Email: addr, Role: "参会人", Status: st,
		})
	}
	return orgEmail, orgName, attendees, selfRSVP
}
