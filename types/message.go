package types

// Message Webhook 消息
type Message struct {
	From      string `json:"from"`
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`

	// 消息类型特定的字段
	Text     *Text     `json:"text,omitempty"`
	Image    *Media    `json:"image,omitempty"`
	Document *Media    `json:"document,omitempty"`
	Audio    *Media    `json:"audio,omitempty"`
	Video    *Media    `json:"video,omitempty"`
	Sticker  *Media    `json:"sticker,omitempty"`
	Location *Location `json:"location,omitempty"`
	Context  *Context  `json:"context,omitempty"`

	// 交互消息
	Interactive *InteractiveResponse `json:"interactive,omitempty"`
}

// InteractiveResponse 交互消息响应
type InteractiveResponse struct {
	Type        string       `json:"type"`
	ButtonReply *ButtonReply `json:"button_reply,omitempty"`
	ListReply   *ListReply   `json:"list_reply,omitempty"`
}

// ButtonReply 按钮回复
type ButtonReply struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// ListReply 列表回复
type ListReply struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}
