package types

// APIResponse API 通用响应
type APIResponse struct {
	MessagingProduct string       `json:"messaging_product"`
	Contacts         []ContactRes `json:"contacts"`
	Messages         []MessageID  `json:"messages"`
	Error            *APIError    `json:"error"`
}

// APIError API 错误信息
type APIError struct {
	Message   string     `json:"message"`
	Type      string     `json:"type"`
	Code      int        `json:"code"`
	FBTraceID string     `json:"fbtrace_id"`
	ErrorData *ErrorData `json:"error_data,omitempty"`
}

// ErrorData 错误详情
type ErrorData struct {
	Details string `json:"details"`
}

// MessageResponse 消息发送响应
type MessageResponse struct {
	APIResponse
	Success bool
}

// MediaUploadResponse 媒体上传响应
type MediaUploadResponse struct {
	ID string `json:"id"`
}

// MediaURLResponse 媒体URL响应
type MediaURLResponse struct {
	URL              string `json:"url"`
	MimeType         string `json:"mime_type"`
	SHA256           string `json:"sha256"`
	FileSize         int    `json:"file_size"`
	MessagingProduct string `json:"messaging_product"`
}

// WebhookVerificationRequest Webhook 验证请求
type WebhookVerificationRequest struct {
	HubMode        string `json:"hub.mode"`
	HubChallenge   string `json:"hub.challenge"`
	HubVerifyToken string `json:"hub.verify_token"`
}

// WebhookMessage  Webhook 消息
type WebhookMessage struct {
	Object string  `json:"object"`
	Entry  []Entry `json:"entry"`
}

// Entry Webhook 入口
type Entry struct {
	ID      string   `json:"id"`
	Changes []Change `json:"changes"`
}

// Change Webhook 变更
type Change struct {
	Value Value  `json:"value"`
	Field string `json:"field"`
}

// Value Webhook 值
type Value struct {
	MessagingProduct string       `json:"messaging_product"`
	Metadata         Metadata     `json:"metadata"`
	Contacts         []ContactRes `json:"contacts"`
	Messages         []Message    `json:"messages"`
}

// Metadata 元数据
type Metadata struct {
	DisplayPhoneNumber string `json:"display_phone_number"`
	PhoneNumberID      string `json:"phone_number_id"`
}
