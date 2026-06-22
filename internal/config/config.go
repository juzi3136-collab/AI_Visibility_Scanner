package config

import (
	"AI_Visibility_Scanner/internal/ai/workflow"
	"os"
	"strconv"
	"time"
)

type Config struct {
	LLMAPIKey  string        // LLM API 密钥
	LLMBaseURL string        // LLM 地址
	LLMModel   string        // LLM 模型名
	LLMTimeout time.Duration // LLM 请求超时时间
}

func Load() Config {
	// 从环境变量读取正式运行配置。
	// llmAPIKey := os.Getenv("KIMI_API_KEY")
	llmAPIKey := "sk-7NQ5YztIYsyENFqQCgT2KfcLPfpxC1QfUVrU8wcgWtG8qahz"
	return Config{
		LLMAPIKey:  llmAPIKey,
		LLMBaseURL: "https://api.moonshot.cn/v1",
		LLMModel:   "kimi-k2.6",
		LLMTimeout: llmTimeout(),
	}
}

func (c Config) WorkflowOptions() workflow.Options {
	// 转换成 workflow 层只关心的运行选项。
	return workflow.Options{
		LLMAPIKey:  c.LLMAPIKey,
		LLMBaseURL: c.LLMBaseURL,
		LLMEnabled: c.LLMAPIKey != "",
		LLMModel:   c.LLMModel,
		LLMTimeout: c.LLMTimeout,
	}
}

func llmTimeout() time.Duration {
	seconds := 240
	if raw := os.Getenv("LLM_TIMEOUT_SECONDS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			seconds = parsed
		}
	}
	return time.Duration(seconds) * time.Second
}
