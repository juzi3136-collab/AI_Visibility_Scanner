package config

import (
	"AI_Visibility_Scanner/internal/ai/workflow"
	"os"
)

type Config struct {
	LLMAPIKey  string // LLM API 密钥
	LLMBaseURL string // LLM 地址
	LLMModel   string // LLM 模型名
}

func Load() Config {
	// 从环境变量读取正式运行配置。
	llmAPIKey := os.Getenv("KIMI_API_KEY")
	return Config{
		LLMAPIKey:  llmAPIKey,
		LLMBaseURL: "https://api.moonshot.cn/v1",
		LLMModel:   "kimi-k2.6",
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
