package chatview

import "omnimail/internal/search"

type ChatConversationQuery struct {
	Keyword    string   `json:"keyword"`
	AccountIDs []string `json:"accountIds,omitempty"`
	Folder     string   `json:"folder,omitempty"`
	LabelIDs   []string `json:"labelIds,omitempty"`
	Tab        string   `json:"tab,omitempty"`
	VipBoost   bool     `json:"vipBoost,omitempty"`
}

type ChatVipPinDTO struct {
	PeerKey      string `json:"peerKey"`
	ContactID    string `json:"contactId,omitempty"`
	DisplayName  string `json:"displayName"`
	PrimaryEmail string `json:"primaryEmail"`
	AvatarText   string `json:"avatarText"`
	AvatarTone   string `json:"avatarTone"`
	UnreadCount  int    `json:"unreadCount"`
}

type ChatMemberBadgeDTO struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	AvatarText string `json:"avatarText"`
	AvatarTone string `json:"avatarTone"`
	IsSelf     bool   `json:"isSelf,omitempty"`
}

type ChatConversationItemDTO struct {
	PeerKey          string               `json:"peerKey"`
	Kind             string               `json:"kind"`
	ManualCategory   string               `json:"manualCategory,omitempty"`
	ContactID        string               `json:"contactId,omitempty"`
	ThreadID         string               `json:"threadId,omitempty"`
	DisplayName      string               `json:"displayName"`
	Subtitle         string               `json:"subtitle,omitempty"`
	PrimaryEmail     string               `json:"primaryEmail"`
	AlternateEmails  []string             `json:"alternateEmails"`
	AvatarText       string               `json:"avatarText"`
	AvatarTone       string               `json:"avatarTone"`
	GroupAvatars     []ChatMemberBadgeDTO `json:"groupAvatars,omitempty"`
	ParticipantCount int                  `json:"participantCount"`
	AccountIDs       []string             `json:"accountIds"`
	AccountTags      []string             `json:"accountTags"`
	LatestMailID     string               `json:"latestMailId"`
	LatestDirection  string               `json:"latestDirection"`
	LatestSubject    string               `json:"latestSubject"`
	Snippet          string               `json:"snippet"`
	TimeText         string               `json:"timeText"`
	LastMsgAtUnixMs  int64                `json:"lastMsgAtUnixMs"`
	UnreadCount      int                  `json:"unreadCount"`
	TotalCount       int                  `json:"totalCount"`
	VIP              bool                 `json:"vip,omitempty"`
	Starred          bool                 `json:"starred,omitempty"`
	HasAttachment    bool                 `json:"hasAttachment,omitempty"`
}

type ChatConversationListDTO struct {
	VipPins          []ChatVipPinDTO           `json:"vipPins"`
	Items            []ChatConversationItemDTO `json:"items"`
	DirectCount      int                       `json:"directCount"`
	GroupCount       int                       `json:"groupCount"`
	AutomatedCount   int                       `json:"automatedCount"`
	AutomatedUnread  int                       `json:"automatedUnread"`
	AutomatedPreview string                    `json:"automatedPreview,omitempty"`
}

type ChatTopicSummaryDTO struct {
	TopicKey        string `json:"topicKey"`
	ThreadID        string `json:"threadId"`
	Subject         string `json:"subject"`
	MessageCount    int    `json:"messageCount"`
	UnreadCount     int    `json:"unreadCount"`
	LastTimeText    string `json:"lastTimeText"`
	LastMsgAtUnixMs int64  `json:"lastMsgAtUnixMs"`
}

type ChatPendingQuestionDTO struct {
	ID           string `json:"id"`
	Text         string `json:"text"`
	SourceMailID string `json:"sourceMailId"`
}

type ChatPendingCardDTO struct {
	MailID       string                   `json:"mailId"`
	DeadlineText string                   `json:"deadlineText,omitempty"`
	Questions    []ChatPendingQuestionDTO `json:"questions"`
}

type ChatGroupSuggestionDTO struct {
	Title       string               `json:"title"`
	SubjectHint string               `json:"subjectHint"`
	ReasonText  string               `json:"reasonText"`
	Members     []ChatMemberBadgeDTO `json:"members"`
}

type ChatBubbleDTO struct {
	MeetingInvite       *search.MeetingInviteDTO   `json:"meetingInvite,omitempty"`
	ID                  string                     `json:"id"`
	ThreadID            string                     `json:"threadId"`
	TopicKey            string                     `json:"topicKey"`
	AccountID           string                     `json:"accountId"`
	AccountTag          string                     `json:"accountTag"`
	Folder              string                     `json:"folder"`
	Direction           string                     `json:"direction"`
	SenderName          string                     `json:"senderName"`
	SenderEmail         string                     `json:"senderEmail"`
	ViaAliasEmail       string                     `json:"viaAliasEmail,omitempty"`
	AvatarText          string                     `json:"avatarText"`
	AvatarTone          string                     `json:"avatarTone"`
	Recipients          string                     `json:"recipients"`
	Cc                  string                     `json:"cc,omitempty"`
	CcAddedNames        []string                   `json:"ccAddedNames,omitempty"`
	Subject             string                     `json:"subject"`
	NormalizedTopic     string                     `json:"normalizedTopic"`
	CleanParagraphs     []string                   `json:"cleanParagraphs"`
	FullParagraphs      []string                   `json:"fullParagraphs,omitempty"`
	TrimmedQuoteLines   int                        `json:"trimmedQuoteLines,omitempty"`
	HasTrimmedQuote     bool                       `json:"hasTrimmedQuote,omitempty"`
	BodyHTML            string                     `json:"bodyHtml,omitempty"`
	HasBodyHTML         bool                       `json:"hasBodyHtml,omitempty"`
	PreferRichHTML      bool                       `json:"preferRichHtml,omitempty"`
	HasRemoteImages     bool                       `json:"hasRemoteImages,omitempty"`
	RemoteImagesAllowed bool                       `json:"remoteImagesAllowed,omitempty"`
	TimeText            string                     `json:"timeText"`
	FullTimeText        string                     `json:"fullTimeText"`
	SentAtUnixMs        int64                      `json:"sentAtUnixMs"`
	Unread              bool                       `json:"unread,omitempty"`
	Starred             bool                       `json:"starred,omitempty"`
	OutboxJobID         string                     `json:"outboxJobId,omitempty"`
	OutboxState         string                     `json:"outboxState,omitempty"`
	OutboxNotBeforeMs   int64                      `json:"outboxNotBeforeMs,omitempty"`
	OutboxError         string                     `json:"outboxError,omitempty"`
	Attachments         []search.AttachmentDTO     `json:"attachments"`
	SecurityWarning     *search.SecurityWarningDTO `json:"securityWarning,omitempty"`
}

type ChatConversationDetailDTO struct {
	Conversation       ChatConversationItemDTO `json:"conversation"`
	Company            string                  `json:"company,omitempty"`
	Title              string                  `json:"title,omitempty"`
	Groups             []string                `json:"groups"`
	Participants       []ChatMemberBadgeDTO    `json:"participants"`
	Topics             []ChatTopicSummaryDTO   `json:"topics"`
	Messages           []ChatBubbleDTO         `json:"messages"`
	SharedAttachments  []search.AttachmentDTO  `json:"sharedAttachments"`
	PendingReply       *ChatPendingCardDTO     `json:"pendingReply,omitempty"`
	GroupSuggestion    *ChatGroupSuggestionDTO `json:"groupSuggestion,omitempty"`
	DefaultAccountID   string                  `json:"defaultAccountId"`
	DefaultReplyMailID string                  `json:"defaultReplyMailId"`
	HistoryIncomplete  bool                    `json:"historyIncomplete,omitempty"`
	RemoteRemaining    int                     `json:"remoteRemaining,omitempty"`
	HistoryAccountIDs  []string                `json:"historyAccountIds,omitempty"`
	HasMoreOlder       bool                    `json:"hasMoreOlder,omitempty"`
	NextBeforeCursor   string                  `json:"nextBeforeCursor,omitempty"`
	TotalMessageCount  int                     `json:"totalMessageCount"`
	AllMessageIDs      []string                `json:"allMessageIds,omitempty"`
}
