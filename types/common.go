package types

// Language 语言设置
type Language struct {
	Code string `json:"code"`
}

// Contact 联系人信息
type ContactRes struct {
	Input string `json:"input"`
	WaID  string `json:"wa_id"`
}

// MessageID 消息ID
type MessageID struct {
	ID string `json:"id"`
}
