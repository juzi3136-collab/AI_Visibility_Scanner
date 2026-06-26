# AI Visibility Scanner

## 项目简介

AI Visibility Scanner（AI 可见性扫描器）是一套面向企业官网、品牌官网、产品站和内容站的 AI 可见性诊断系统。

随着 ChatGPT、Claude、Gemini、Perplexity、Qwen 等 AI 搜索产品逐渐成为新的流量入口，网站除了传统 SEO（搜索引擎优化）之外，还需要关注：

* AI Search Optimization（AISO）
* Generative Engine Optimization（GEO）
* AI Discoverability（AI 可发现性）

本项目通过自动化扫描网站结构、内容和技术实现，评估网站被 AI 检索、理解和引用的能力，并输出针对性的优化建议。

## 运行配置

服务通过环境变量读取系统大脑 LLM 和 Kimi web_search 配置。LLM 是系统的大脑，负责语义复核与判断；Kimi web_search 只作为搜索能力使用，目前只适配 Kimi。

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `AVS_LLM_API_KEY` | 空 | 系统大脑 LLM API key，用于语义复核与判断 |
| `AVS_LLM_BASE_URL` | 空 | 系统大脑 LLM OpenAI-compatible endpoint |
| `AVS_LLM_MODEL` | 空 | 系统大脑 LLM 模型 |
| `KIMI_API_KEY` | 空 | Kimi web_search API key，只用于搜索能力 |

## Docker 部署

构建后端镜像：

```bash
docker build -t ai-visibility-scanner-backend .
```

运行后端服务：

```bash
docker run -d \
  --name ai-visibility-scanner-backend \
  --restart unless-stopped \
  -p 8080:8080 \
  -e AVS_LLM_API_KEY="$AVS_LLM_API_KEY" \
  -e AVS_LLM_BASE_URL="$AVS_LLM_BASE_URL" \
  -e AVS_LLM_MODEL="$AVS_LLM_MODEL" \
  -e KIMI_API_KEY="$KIMI_API_KEY" \
  ai-visibility-scanner-backend
```

健康检查：

```bash
curl http://localhost:8080/api/health
```

## 项目目标

本项目主要回答三个问题：

### 1. AI 能否抓取到网站？

评估网站是否允许 AI 和搜索引擎访问。

### 2. AI 能否理解网站？

评估网站结构是否足够清晰，是否能够被 AI 正确理解。

### 3. AI 是否愿意引用网站内容？

评估网站内容质量、实体关联度和知识表达能力。
