package search

import (
	"encoding/json"

	"omnimail/internal/otp"
)

func decodeMailExtras(otpJSON, meetingJSON string) (*otp.MailOtpDTO, *MeetingInviteDTO) {
	var extracted *otp.MailOtpDTO
	var meeting *MeetingInviteDTO
	if otpJSON != "" {
		var value otp.MailOtpDTO
		if json.Unmarshal([]byte(otpJSON), &value) == nil && value.Valid() {
			extracted = &value
		}
	}
	if meetingJSON != "" {
		var value MeetingInviteDTO
		if json.Unmarshal([]byte(meetingJSON), &value) == nil && value.Title != "" {
			meeting = &value
		}
	}
	return extracted, meeting
}
