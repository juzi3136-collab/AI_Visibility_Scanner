package config

import (
	"AI_Visibility_Scanner/internal/ai/workflow"
	"os"
	"strings"
)

type Config struct {
	LLMAPIKey  string // LLM API 密钥
	LLMBaseURL string // LLM 地址
	LLMModel   string // LLM 模型名
}

func Load() Config {
	// 从环境变量读取正式运行配置。
	llmAPIKey := firstNonEmpty(os.Getenv("LLM_API_KEY"), os.Getenv("MOONSHOT_API_KEY"), os.Getenv("KIMI_API_KEY"))
	return Config{
		LLMAPIKey:  llmAPIKey,
		LLMBaseURL: defaultLLMBaseURL(llmAPIKey),
		LLMModel:   defaultLLMModel(llmAPIKey),
	}
}

func TestLoad() Config {
	// 本地测试入口使用同一套环境变量解析逻辑。
	llmAPIKey := firstNonEmpty(os.Getenv("LLM_API_KEY"), os.Getenv("MOONSHOT_API_KEY"), os.Getenv("KIMI_API_KEY"))
	return Config{
		LLMAPIKey:  llmAPIKey,
		LLMBaseURL: defaultLLMBaseURL(llmAPIKey),
		LLMModel:   defaultLLMModel(llmAPIKey),
	}
}

func (c Config) WorkflowOptions() workflow.Options {
	// 转换成 workflow 层只关心的运行选项。
	return workflow.Options{
		LLMAPIKey:  c.LLMAPIKey,
		LLMBaseURL: c.LLMBaseURL,
		LLMEnabled: c.LLMAPIKey != "",
		LLMModel:   c.LLMModel,
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func defaultLLMBaseURL(apiKey string) string {
	if baseURL := firstNonEmpty(os.Getenv("LLM_BASE_URL"), os.Getenv("MOONSHOT_BASE_URL"), os.Getenv("KIMI_BASE_URL")); baseURL != "" {
		return baseURL
	}
	if apiKey == "" {
		return ""
	}
	if strings.TrimSpace(os.Getenv("OPENAI_API_KEY")) != "" {
		return "https://api.openai.com/v1"
	}
	return "https://api.moonshot.cn/v1"
}

func defaultLLMModel(apiKey string) string {
	if model := firstNonEmpty(os.Getenv("LLM_MODEL"), os.Getenv("MOONSHOT_MODEL"), os.Getenv("KIMI_MODEL")); model != "" {
		return model
	}
	if apiKey == "" {
		return ""
	}
	if strings.TrimSpace(os.Getenv("OPENAI_API_KEY")) != "" {
		return "gpt-4.1-mini"
	}
	return "kimi-k2.6"
}
