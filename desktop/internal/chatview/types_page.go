package chatview

type ChatConversationPageQuery struct {
	PeerKey      string   `json:"peerKey"`
	AccountIDs   []string `json:"accountIds,omitempty"`
	BeforeCursor string   `json:"beforeCursor,omitempty"`
	Limit        int      `json:"limit,omitempty"`
}

type ChatBubblePageDTO struct {
	Messages          []ChatBubbleDTO `json:"messages"`
	HasMoreOlder      bool            `json:"hasMoreOlder"`
	NextBeforeCursor  string          `json:"nextBeforeCursor,omitempty"`
	TotalMessageCount int             `json:"totalMessageCount"`
}

type ChatBubbleHTMLDTO struct {
	MailID              string `json:"mailId"`
	BodyHTML            string `json:"bodyHtml"`
	HasRemoteImages     bool   `json:"hasRemoteImages"`
	RemoteImagesAllowed bool   `json:"remoteImagesAllowed"`
}
