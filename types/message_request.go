package types

const (
	MessagingProduct        = "whatsapp"
	RecipientTypeIndividual = "individual"
	TypeText                = "text"
	TypeVideo               = "video"
	TypeAudio               = "audio"
	TypeSticker             = "sticker"
	TypeDocument            = "document"
	TypeImage               = "image"
	TypeLocation            = "location"
	TypeReaction            = "reaction"
	TypeContacts            = "contacts"
	TypeInteractive         = "interactive"
	TypeTemplate            = "template"
)

const (
	TypeInteractiveLocationRequest = "location_request_message"
	TypeInteractiveCTAURL          = "cta_url"
	TypeInteractiveButton          = "button"
	TypeInteractiveFlow            = "flow"
	InteractionActionSendLocation  = "send_location"
	InteractiveActionCTAURL        = "cta_url"
	InteractiveActionButtonReply   = "reply"
	InteractiveActionFlow          = "flow"
)

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	MessagingProduct string           `json:"messaging_product"`
	RecipientType    string           `json:"recipient_type"`
	To               string           `json:"to"`
	Type             string           `json:"type"`
	Context          *Context         `json:"context,omitempty"`
	Text             *Text            `json:"text,omitempty"`
	Location         *Location        `json:"location,omitempty"`
	Reaction         *Reaction        `json:"reaction,omitempty"` // 给消息添加表情包
	Contacts         []*Contact       `json:"contacts,omitempty"`
	Interactive      *Interactive     `json:"interactive,omitempty"`
	Document         *Document        `json:"document,omitempty"`
	Sticker          *Sticker         `json:"sticker,omitempty"`
	Image            *Image           `json:"image,omitempty"`
	Audio            *Audio           `json:"audio,omitempty"`
	Video            *Video           `json:"video,omitempty"`
	Template         *Template        `json:"template,omitempty"`
	TypingIndicator  *TypingIndicator `json:"typing_indicator,omitempty"`
	Status           *string          `json:"status,omitempty"`
	MessageID        *string          `json:"message_id,omitempty"`
}

// Text 文本消息内容
type Text struct {
	Body       string `json:"body"`
	PreviewURL bool   `json:"preview_url,omitempty"`
}

// Template 模板消息内容
type Template struct {
	Name       string      `json:"name"`
	Language   Language    `json:"language"`
	Components []Component `json:"components,omitempty"`
}

// TypingIndicator 输入状态
type TypingIndicator struct {
	Type string `json:"type"`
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

// Interactive 交互消息内容
type Interactive struct {
	Type   string             `json:"type,omitempty"`
	Action *InteractiveAction `json:"action,omitempty"`
	Body   *InteractiveBody   `json:"body,omitempty"`
	Footer *InteractiveFooter `json:"footer,omitempty"`
	Header *InteractiveHeader `json:"header,omitempty"`
}

type InteractiveAction struct {
	Button            string                       `json:"button,omitempty"`
	Buttons           []*InteractiveButton         `json:"buttons,omitempty"`
	CatalogID         string                       `json:"catalog_id,omitempty"`
	ProductRetailerID string                       `json:"product_retailer_id,omitempty"`
	Sections          []*InteractiveSection        `json:"sections,omitempty"`
	Name              string                       `json:"name,omitempty"`
	Parameters        *InteractiveActionParameters `json:"parameters,omitempty"`
}

type InteractiveButton struct {
	Type  string                  `json:"type,omitempty"`
	Title string                  `json:"title,omitempty"`
	ID    string                  `json:"id,omitempty"`
	Reply *InteractiveReplyButton `json:"reply,omitempty"`
}

type InteractiveReplyButton struct {
	ID    string `json:"id,omitempty"`
	Title string `json:"title,omitempty"`
}

type InteractiveSection struct {
	Title        string                   `json:"title,omitempty"`
	ProductItems []*Product               `json:"product_items,omitempty"`
	Rows         []*InteractiveSectionRow `json:"rows,omitempty"`
}

type Product struct {
	RetailerID string `json:"product_retailer_id,omitempty"`
}

type InteractiveSectionRow struct {
	ID          string `json:"id,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

type InteractiveActionParameters struct {
	DisplayText        string             `json:"display_text,omitempty"`
	URL                string             `json:"url,omitempty"`
	FlowMessageVersion string             `json:"flow_message_version"`
	FlowToken          string             `json:"flow_token"`
	FlowID             string             `json:"flow_id"`
	FlowCTA            string             `json:"flow_cta"`
	FlowAction         string             `json:"flow_action"`
	FlowActionPayload  *FlowActionPayload `json:"flow_action_payload"`
}

type FlowActionPayload struct {
	Screen string                 `json:"screen"`
	Data   map[string]interface{} `json:"data"`
}

type InteractiveBody struct {
	Text string `json:"text,omitempty"`
}

type InteractiveFooter struct {
	Text string `json:"text,omitempty"`
}

type InteractiveHeader struct {
	Document *Document `json:"document,omitempty"`
	Image    *Image    `json:"image,omitempty"`
	Video    *Video    `json:"video,omitempty"`
	Text     string    `json:"text,omitempty"`
	Type     string    `json:"type,omitempty"`
}

// Location 位置消息内容
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Name      string  `json:"name,omitempty"`
	Address   string  `json:"address,omitempty"`
}

type Reaction struct {
	MessageID string `json:"message_id"`
	Emoji     string `json:"emoji"`
}

type Document struct {
	ID       string `json:"id,omitempty"`
	Link     string `json:"link,omitempty"`
	Caption  string `json:"caption,omitempty"`
	Filename string `json:"filename,omitempty"`
}

type Sticker struct {
	ID   string `json:"id,omitempty"`
	Link string `json:"link,omitempty"`
}

type Video struct {
	ID      string `json:"id,omitempty"`
	Link    string `json:"link,omitempty"`
	Caption string `json:"caption,omitempty"`
}

type Image struct {
	ID       string `json:"id,omitempty"`
	Link     string `json:"link,omitempty"`
	Caption  string `json:"caption,omitempty"`
	Filename string `json:"filename,omitempty"`
}

type Audio struct {
	ID string `json:"id,omitempty"`
}

// Context 消息上下文
type Context struct {
	MessageID string `json:"message_id"`
}
