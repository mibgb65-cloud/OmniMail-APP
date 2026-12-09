package jmap

import (
	"encoding/json"
	"time"
)

const (
	Core       = "urn:ietf:params:jmap:core"
	Mail       = "urn:ietf:params:jmap:mail"
	Submission = "urn:ietf:params:jmap:submission"
)

type Session struct {
	Capabilities    map[string]json.RawMessage `json:"capabilities"`
	Accounts        map[string]Account         `json:"accounts"`
	PrimaryAccounts map[string]string          `json:"primaryAccounts"`
	Username        string                     `json:"username"`
	APIURL          string                     `json:"apiUrl"`
	DownloadURL     string                     `json:"downloadUrl"`
	UploadURL       string                     `json:"uploadUrl"`
	EventSourceURL  string                     `json:"eventSourceUrl"`
	State           string                     `json:"state"`
}

type Account struct {
	IsReadOnly          bool                       `json:"isReadOnly"`
	AccountCapabilities map[string]json.RawMessage `json:"accountCapabilities"`
}

type Invocation struct {
	Name string
	Args json.RawMessage
	ID   string
}

func (i Invocation) MarshalJSON() ([]byte, error) {
	return json.Marshal([3]any{i.Name, i.Args, i.ID})
}

func (i *Invocation) UnmarshalJSON(data []byte) error {
	var tuple []json.RawMessage
	if err := json.Unmarshal(data, &tuple); err != nil {
		return err
	}
	if len(tuple) != 3 {
		return errInvalidResponse
	}
	if err := json.Unmarshal(tuple[0], &i.Name); err != nil {
		return err
	}
	i.Args = tuple[1]
	return json.Unmarshal(tuple[2], &i.ID)
}

type Request struct {
	Using       []string     `json:"using"`
	MethodCalls []Invocation `json:"methodCalls"`
}

type Response struct {
	MethodResponses []Invocation `json:"methodResponses"`
}

type ResultReference struct {
	ResultOf string `json:"resultOf"`
	Name     string `json:"name"`
	Path     string `json:"path"`
}

type Mailbox struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ParentID    string `json:"parentId"`
	Role        string `json:"role"`
	TotalEmails int    `json:"totalEmails"`
	Unread      int    `json:"unreadEmails"`
}

type Address struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type BodyPart struct {
	PartID      string     `json:"partId"`
	BlobID      string     `json:"blobId"`
	CID         string     `json:"cid"`
	Disposition string     `json:"disposition"`
	Name        string     `json:"name"`
	Type        string     `json:"type"`
	Size        int64      `json:"size"`
	SubParts    []BodyPart `json:"subParts,omitempty"`
}

type BodyValue struct {
	Value       string `json:"value"`
	IsTruncated bool   `json:"isTruncated"`
}

type Email struct {
	ID            string               `json:"id"`
	BlobID        string               `json:"blobId"`
	ThreadID      string               `json:"threadId"`
	MailboxIDs    map[string]bool      `json:"mailboxIds"`
	Keywords      map[string]bool      `json:"keywords"`
	Size          int64                `json:"size"`
	ReceivedAt    time.Time            `json:"receivedAt"`
	SentAt        time.Time            `json:"sentAt"`
	MessageID     []string             `json:"messageId"`
	InReplyTo     []string             `json:"inReplyTo"`
	References    []string             `json:"references"`
	From          []Address            `json:"from"`
	To            []Address            `json:"to"`
	CC            []Address            `json:"cc"`
	BCC           []Address            `json:"bcc"`
	ReplyTo       []Address            `json:"replyTo"`
	Subject       string               `json:"subject"`
	Preview       string               `json:"preview"`
	TextBody      []BodyPart           `json:"textBody"`
	HTMLBody      []BodyPart           `json:"htmlBody"`
	BodyValues    map[string]BodyValue `json:"bodyValues"`
	Attachments   []BodyPart           `json:"attachments"`
	BodyStructure *BodyPart            `json:"bodyStructure,omitempty"`
}

type Identity struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type EmailSubmission struct {
	IdentityID string   `json:"identityId"`
	EmailID    string   `json:"emailId"`
	Envelope   Envelope `json:"envelope"`
}

type Envelope struct {
	MailFrom EnvelopeAddress   `json:"mailFrom"`
	RcptTo   []EnvelopeAddress `json:"rcptTo"`
}

type EnvelopeAddress struct {
	Email string `json:"email"`
}

type StateChange struct {
	Type    string                       `json:"@type"`
	Changed map[string]map[string]string `json:"changed"`
}
