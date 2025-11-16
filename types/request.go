package types

import "fmt"

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	MessagingProduct string       `json:"messaging_product"`
	RecipientType    string       `json:"recipient_type"`
	To               string       `json:"to"`
	Type             string       `json:"type"`
	Text             *Text        `json:"text,omitempty"`
	Template         *Template    `json:"template,omitempty"`
	Image            *Media       `json:"image,omitempty"`
	Document         *Media       `json:"document,omitempty"`
	Audio            *Media       `json:"audio,omitempty"`
	Video            *Media       `json:"video,omitempty"`
	Sticker          *Media       `json:"sticker,omitempty"`
	Interactive      *Interactive `json:"interactive,omitempty"`
	Location         *Location    `json:"location,omitempty"`
	Context          *Context     `json:"context,omitempty"`
}

// NewTextRequest 创建文本消息请求
func NewTextRequest(to, text string) *SendMessageRequest {
	return &SendMessageRequest{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             "text",
		Text: &Text{
			Body: text,
		},
	}
}

// NewTemplateRequest 创建模板消息请求
func NewTemplateRequest(to, templateName, language string) *SendMessageRequest {
	return &SendMessageRequest{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             "template",
		Template: &Template{
			Name:     templateName,
			Language: Language{Code: language},
		},
	}
}

// Validate 验证请求
func (r *SendMessageRequest) Validate() error {
	if r.To == "" {
		return fmt.Errorf("recipient is required")
	}

	switch r.Type {
	case "text":
		if r.Text == nil {
			return fmt.Errorf("text content is required for text message")
		}
		return r.Text.Validate()
	case "template":
		if r.Template == nil {
			return fmt.Errorf("template content is required for template message")
		}
		return r.Template.Validate()
	case "image", "document", "audio", "video", "sticker":
		if r.getMedia() == nil {
			return fmt.Errorf("media content is required for %s message", r.Type)
		}
		return r.getMedia().Validate()
	case "interactive":
		if r.Interactive == nil {
			return fmt.Errorf("interactive content is required for interactive message")
		}
		return r.Interactive.Validate()
	case "location":
		if r.Location == nil {
			return fmt.Errorf("location content is required for location message")
		}
		return r.Location.Validate()
	default:
		return fmt.Errorf("unsupported message type: %s", r.Type)
	}
}

func (r *SendMessageRequest) getMedia() *Media {
	switch r.Type {
	case "image":
		return r.Image
	case "document":
		return r.Document
	case "audio":
		return r.Audio
	case "video":
		return r.Video
	case "sticker":
		return r.Sticker
	default:
		return nil
	}
}

// Text 文本消息内容
type Text struct {
	Body       string `json:"body"`
	PreviewURL bool   `json:"preview_url,omitempty"`
}

// Validate 验证文本消息
func (t *Text) Validate() error {
	if t.Body == "" {
		return fmt.Errorf("text body cannot be empty")
	}
	if len(t.Body) > 4096 {
		return fmt.Errorf("text too long: %d characters (max 4096)", len(t.Body))
	}
	return nil
}

// Template 模板消息内容
type Template struct {
	Name       string      `json:"name"`
	Language   Language    `json:"language"`
	Components []Component `json:"components,omitempty"`
}

// Validate 验证模板消息
func (t *Template) Validate() error {
	if t.Name == "" {
		return fmt.Errorf("template name cannot be empty")
	}
	if t.Language.Code == "" {
		return fmt.Errorf("language code cannot be empty")
	}
	return nil
}

// Component 模板组件
type Component struct {
	Type       string      `json:"type"`
	Parameters []Parameter `json:"parameters,omitempty"`
}

// Parameter 模板参数
type Parameter struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// Media 媒体消息内容
type Media struct {
	ID       string `json:"id,omitempty"`
	Link     string `json:"link,omitempty"`
	Caption  string `json:"caption,omitempty"`
	Filename string `json:"filename,omitempty"`
}

// Validate 验证媒体消息
func (m *Media) Validate() error {
	if m.ID == "" && m.Link == "" {
		return fmt.Errorf("media must have either ID or Link")
	}
	return nil
}

// Interactive 交互消息内容
type Interactive struct {
	Type   string  `json:"type"`
	Header *Header `json:"header,omitempty"`
	Body   *Body   `json:"body,omitempty"`
	Footer *Footer `json:"footer,omitempty"`
	Action Action  `json:"action"`
}

// Validate 验证交互消息
func (i *Interactive) Validate() error {
	if i.Type == "" {
		return fmt.Errorf("interactive type is required")
	}
	if i.Action.Buttons == nil && i.Action.Sections == nil {
		return fmt.Errorf("interactive action must have buttons or sections")
	}
	return nil
}

// Header 消息头部
type Header struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// Body 消息正文
type Body struct {
	Text string `json:"text"`
}

// Footer 消息脚注
type Footer struct {
	Text string `json:"text"`
}

// Action 交互动作
type Action struct {
	Button   string    `json:"button,omitempty"`
	Buttons  []Button  `json:"buttons,omitempty"`
	Sections []Section `json:"sections,omitempty"`
}

// Button 按钮
type Button struct {
	Type  string `json:"type"`
	Reply Reply  `json:"reply"`
}

// Reply 回复按钮
type Reply struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Section 列表部分
type Section struct {
	Title string `json:"title"`
	Rows  []Row  `json:"rows"`
}

// Row 列表行
type Row struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

// Location 位置消息内容
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Name      string  `json:"name,omitempty"`
	Address   string  `json:"address,omitempty"`
}

// Validate 验证位置消息
func (l *Location) Validate() error {
	if l.Latitude < -90 || l.Latitude > 90 {
		return fmt.Errorf("invalid latitude: %f", l.Latitude)
	}
	if l.Longitude < -180 || l.Longitude > 180 {
		return fmt.Errorf("invalid longitude: %f", l.Longitude)
	}
	return nil
}

// Context 消息上下文
type Context struct {
	MessageID string `json:"message_id"`
}
