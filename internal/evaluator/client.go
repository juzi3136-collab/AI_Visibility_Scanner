package evaluator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type ClientOptions struct {
	APIKey     string        // LLM API 密钥
	BaseURL    string        // LLM 基础地址
	Model      string        // 模型名
	Timeout    time.Duration // 请求超时时间
	HTTPClient *http.Client  // 测试时可注入 client
}

type Client struct {
	apiKey     string
	baseURL    string
	model      string
	httpClient *http.Client
}

const kimiTemperature = 1.0

var allowedTemperaturePattern = regexp.MustCompile(`only\s+([0-9]+(?:\.[0-9]+)?)\s+is allowed`)

type chatCompletionRequest struct {
	Model          string         `json:"model"`
	Messages       []chatMessage  `json:"messages"`
	Temperature    float64        `json:"temperature"`
	ResponseFormat responseFormat `json:"response_format"`
	Tools          []chatTool     `json:"tools,omitempty"`    // Kimi 内置工具声明。
	Thinking       map[string]any `json:"thinking,omitempty"` // web-search 要求关闭 thinking。
}

type chatMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
	ToolCalls  []toolCall `json:"tool_calls,omitempty"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type chatTool struct {
	Type     string       `json:"type"`
	Function toolFunction `json:"function"`
}

type toolFunction struct {
	Name string `json:"name"`
}

type toolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type,omitempty"`
	Function toolFunctionCall `json:"function"`
}

type toolFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message      chatMessage `json:"message"`
		FinishReason string      `json:"finish_reason,omitempty"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type,omitempty"`
		Code    any    `json:"code,omitempty"`
	} `json:"error,omitempty"`
}

func NewClient(options ClientOptions) Client {
	// 创建 OpenAI-compatible chat completions client。
	httpClient := options.HTTPClient
	if httpClient == nil {
		timeout := options.Timeout
		if timeout <= 0 {
			timeout = 340 * time.Second
		}
		httpClient = &http.Client{Timeout: timeout}
	}
	return Client{
		apiKey:     strings.TrimSpace(options.APIKey),
		baseURL:    strings.TrimRight(strings.TrimSpace(options.BaseURL), "/"),
		model:      strings.TrimSpace(options.Model),
		httpClient: httpClient,
	}
}

func (c Client) CompleteJSON(ctx context.Context, systemPrompt string, userPrompt string) (string, error) {
	// 调用 /chat/completions，并通过 response_format 要求 JSON object。
	messages := []chatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}
	return c.completeJSONWithMessages(ctx, messages, nil)
}

func (c Client) CompleteWebSearchJSON(ctx context.Context, systemPrompt string, userPrompt string) (string, bool, error) {
	// 使用 Kimi 内置 $web_search 工具完成联网搜索，并要求最终返回 JSON object。
	messages := []chatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}
	tools := []chatTool{
		{
			Type:     "builtin_function",
			Function: toolFunction{Name: "$web_search"}, // Kimi 官方内置联网搜索。
		},
	}

	response, err := c.chat(ctx, chatCompletionRequest{
		Model:          c.model,
		Messages:       messages,
		Temperature:    kimiTemperature,
		ResponseFormat: responseFormat{Type: "json_object"},
		Tools:          tools,
		Thinking:       map[string]any{"type": "disabled"},
	})
	if err != nil {
		return "", false, err
	}

	if len(response.Choices) == 0 {
		return "", false, fmt.Errorf("LLM API 未返回候选结果")
	}

	choice := response.Choices[0]
	if len(choice.Message.ToolCalls) == 0 {
		// 模型可能直接返回 JSON，说明它没有触发联网搜索工具。
		content := strings.TrimSpace(choice.Message.Content)
		if content == "" {
			return "", false, fmt.Errorf("LLM API 返回内容为空")
		}
		return content, false, nil
	}

	messages = append(messages, choice.Message) // 第二轮请求必须带回 assistant 的 tool_calls。
	for _, call := range choice.Message.ToolCalls {
		name := call.Function.Name
		if name == "$web_search" {
			// Kimi 文档要求将 tool_call.function.arguments 原样作为工具结果回传。
			toolContent := normalizeWebSearchToolContent(call.Function.Arguments)
			messages = append(messages, chatMessage{
				Role:       "tool",
				ToolCallID: call.ID,
				Name:       name,
				Content:    toolContent,
			})
		} else {
			toolContentBytes, _ := json.Marshal("Error: unable to find tool by name '" + name + "'")
			messages = append(messages, chatMessage{
				Role:       "tool",
				ToolCallID: call.ID,
				Name:       name,
				Content:    string(toolContentBytes),
			})
		}
	}

	content, err := c.completeJSONWithMessages(ctx, messages, tools)
	return content, true, err
}

func normalizeWebSearchToolContent(arguments string) string {
	// 文档要求回传 arguments；这里规整成 JSON 字符串，避免转义不一致。
	var parsed any
	if err := json.Unmarshal([]byte(arguments), &parsed); err == nil {
		bytes, err := json.Marshal(parsed)
		if err == nil {
			return string(bytes)
		}
	}
	bytes, _ := json.Marshal(arguments)
	return string(bytes)
}

func (c Client) completeJSONWithMessages(ctx context.Context, messages []chatMessage, tools []chatTool) (string, error) {
	if c.apiKey == "" {
		return "", fmt.Errorf("LLM API 密钥为空")
	}
	if c.baseURL == "" {
		return "", fmt.Errorf("LLM 基础 URL 为空")
	}
	if c.model == "" {
		return "", fmt.Errorf("LLM 模型名称为空")
	}

	payload := chatCompletionRequest{
		Model:          c.model,
		Messages:       messages,
		Temperature:    kimiTemperature,
		ResponseFormat: responseFormat{Type: "json_object"},
		Tools:          tools,
	}
	if len(tools) > 0 {
		payload.Thinking = map[string]any{"type": "disabled"} // Kimi web-search 需要禁用思考。
	}

	response, err := c.chat(ctx, payload)
	if err != nil {
		return "", err
	}
	if response.Error != nil {
		return "", fmt.Errorf("LLM API 返回错误：%s", response.Error.Message)
	}
	if len(response.Choices) == 0 {
		return "", fmt.Errorf("LLM API 未返回候选结果")
	}
	content := strings.TrimSpace(response.Choices[0].Message.Content)
	if content == "" {
		return "", fmt.Errorf("LLM API 返回内容为空")
	}
	return content, nil
}

func (c Client) chat(ctx context.Context, payload chatCompletionRequest) (chatCompletionResponse, error) {
	var decoded chatCompletionResponse

	for attempt := 0; attempt < 2; attempt++ {
		body, err := json.Marshal(payload)
		if err != nil {
			return decoded, err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
		if err != nil {
			return decoded, err
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey) // Kimi/Moonshot 兼容 Bearer 鉴权。
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return decoded, err
		}

		respBody, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		closeErr := resp.Body.Close()
		if readErr != nil {
			return decoded, readErr
		}
		if closeErr != nil {
			return decoded, closeErr
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			message := strings.TrimSpace(string(respBody))
			if attempt == 0 {
				if allowedTemperature, ok := allowedTemperatureFromError(message); ok {
					payload.Temperature = allowedTemperature
					continue
				}
			}
			return decoded, fmt.Errorf("LLM API 返回异常状态码 %d：%s", resp.StatusCode, message)
		}

		if err := json.Unmarshal(respBody, &decoded); err != nil {
			return decoded, err
		}
		return decoded, nil
	}

	return decoded, fmt.Errorf("LLM API 请求重试后仍失败")
}

func allowedTemperatureFromError(message string) (float64, bool) {
	match := allowedTemperaturePattern.FindStringSubmatch(message)
	if len(match) < 2 {
		return 0, false
	}
	value, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0, false
	}
	return value, true
}
