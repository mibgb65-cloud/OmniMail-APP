package storage

// 旧版冲突检测先入日程再插邮件，因而留下空 message_id。
// 仅用同账号、UID 和时段都一致的邀请回填，避免把已失效的回执或改期邮件当作原邀请。
const calendarBackfillSQL = `WITH valid AS MATERIALIZED (
	SELECT id,account_id,sent_at,meeting_invite_json AS j FROM messages
	WHERE meeting_invite_json<>'' AND json_valid(meeting_invite_json)
), ranked AS (
	SELECT v.id,v.account_id,e.uid,v.j,
		row_number() OVER (PARTITION BY v.account_id,e.uid
		  ORDER BY CAST(json_extract(v.j,'$.sequence') AS INTEGER) DESC,v.sent_at DESC,v.id DESC) AS rank
	FROM valid v JOIN calendar_events e
	 ON e.account_id=v.account_id AND e.uid=json_extract(v.j,'$.uid')
	AND e.start_at=json_extract(v.j,'$.startAtMs') AND e.end_at=json_extract(v.j,'$.endAtMs')
	WHERE e.message_id='' AND coalesce(json_extract(v.j,'$.method'),'') IN ('REQUEST','PUBLISH','')
)
UPDATE calendar_events AS e SET message_id=r.id,organizer_name=coalesce(json_extract(r.j,'$.organizerName'),''),
	organizer_email=coalesce(json_extract(r.j,'$.organizerEmail'),''),
	location=coalesce(json_extract(r.j,'$.locationText'),''),meeting_link=coalesce(json_extract(r.j,'$.meetingLink'),''),
	description=coalesce(json_extract(r.j,'$.description'),''),timezone=coalesce(json_extract(r.j,'$.timezone'),''),
	is_all_day=coalesce(json_extract(r.j,'$.isAllDay'),0),
	sequence=max(0,coalesce(CAST(json_extract(r.j,'$.sequence') AS INTEGER),0)),
	method=CASE json_extract(r.j,'$.method') WHEN 'PUBLISH' THEN 'PUBLISH' ELSE 'REQUEST' END,
	attendees_json=CASE WHEN json_type(r.j,'$.attendees')='array' THEN json_extract(r.j,'$.attendees') ELSE '[]' END
FROM ranked r WHERE e.uid=r.uid AND e.account_id=r.account_id AND r.rank=1`
