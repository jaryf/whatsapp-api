package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jaryf/whatsapp-api/config"
	"github.com/jaryf/whatsapp-api/types"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"time"
)

// Client WhatsApp API 客户端
type Client struct {
	config     *config.Config
	httpClient *http.Client
	baseURL    string
}

// New 创建新的客户端
func New(cfg *config.Config, opts ...Option) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	client := &Client{
		config:     cfg,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    fmt.Sprintf("%s/%s", cfg.BaseURL, cfg.APIVersion),
	}

	// 应用选项
	for _, opt := range opts {
		opt(client)
	}

	return client, nil
}

// SendMessage 发送消息
func (c *Client) SendMessage(ctx context.Context, req *types.SendMessageRequest) (*types.MessageResponse, error) {
	url := fmt.Sprintf("%s/%s/messages", c.baseURL, c.config.PhoneNumberID)

	resp, err := c.doRequest(ctx, "POST", url, req)
	if err != nil {
		return nil, err
	}

	var apiResp types.APIResponse
	if err := json.Unmarshal(resp, &apiResp); err != nil {
		return nil, fmt.Errorf("unmarshal response failed: %w", err)
	}

	messageResp := &types.MessageResponse{
		APIResponse: apiResp,
		Success:     apiResp.Error == nil,
	}

	if apiResp.Error != nil {
		return messageResp, fmt.Errorf("API error %d: %s", apiResp.Error.Code, apiResp.Error.Message)
	}

	return messageResp, nil
}

// SendText 发送文本消息
func (c *Client) SendText(ctx context.Context, to, text string) (*types.MessageResponse, error) {
	req := &types.SendMessageRequest{
		MessagingProduct: types.MessagingProduct,
		To:               to,
		Type:             types.TypeText,
		Text: &types.Text{
			Body: text,
		},
	}
	return c.SendMessage(ctx, req)
}

// SendTemplate 发送模板消息
func (c *Client) SendTemplate(ctx context.Context, to string, tmpReq *types.Template) (*types.MessageResponse, error) {
	req := &types.SendMessageRequest{
		MessagingProduct: types.MessagingProduct,
		To:               to,
		Type:             types.TypeTemplate,
		Template:         tmpReq,
	}
	return c.SendMessage(ctx, req)
}

// UploadMedia 上传媒体文件
func (c *Client) UploadMedia(ctx context.Context, file io.Reader, filename, mimeType string) (*types.MediaUploadResponse, error) {
	url := fmt.Sprintf("%s/%s/media", c.baseURL, c.config.PhoneNumberID)

	// 创建表单数据
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, fmt.Errorf("create form file failed: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("copy file data failed: %w", err)
	}

	if err := writer.WriteField("messaging_product", "whatsapp"); err != nil {
		return nil, fmt.Errorf("write field failed: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close writer failed: %w", err)
	}

	resp, err := c.doRawRequest(ctx, "POST", url, body, writer.FormDataContentType())
	if err != nil {
		return nil, err
	}

	var mediaResp types.MediaUploadResponse
	if err := json.Unmarshal(resp, &mediaResp); err != nil {
		return nil, fmt.Errorf("unmarshal media response failed: %w", err)
	}

	return &mediaResp, nil
}

// GetMediaURL 获取媒体文件URL
func (c *Client) GetMediaURL(ctx context.Context, mediaID string) (*types.MediaURLResponse, error) {
	url := fmt.Sprintf("%s/%s", c.baseURL, mediaID)

	resp, err := c.doRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	var mediaResp types.MediaURLResponse
	if err := json.Unmarshal(resp, &mediaResp); err != nil {
		return nil, fmt.Errorf("unmarshal media URL response failed: %w", err)
	}

	return &mediaResp, nil
}

// DownloadMedia 下载媒体文件
func (c *Client) DownloadMedia(ctx context.Context, mediaURL string) ([]byte, string, error) {
	resp, err := c.doRequest(ctx, "GET", mediaURL, nil)
	if err != nil {
		return nil, "", err
	}

	// TODO 这里需要根据实际响应获取 MIME 类型
	return resp, "application/octet-stream", nil
}

// doRequest 执行 JSON 请求
func (c *Client) doRequest(ctx context.Context, method, url string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body failed: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	return c.doRawRequest(ctx, method, url, reqBody, "application/json")
}

// doRawRequest 执行原始请求
func (c *Client) doRawRequest(ctx context.Context, method, url string, body io.Reader, contentType string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.config.AccessToken)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	if c.config.Debug {
		log.Println("Response:", string(respBody))
	}

	if resp.StatusCode != http.StatusOK {
		return respBody, fmt.Errorf("HTTP error: status %d, response: %v", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}
