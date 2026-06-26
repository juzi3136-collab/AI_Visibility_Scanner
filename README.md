# AI Visibility Scanner

## 项目简介

AI Visibility Scanner（AI 可见性扫描器）是一套面向企业官网、品牌官网、产品站和内容站的 AI 可见性诊断系统。

随着 ChatGPT、Claude、Gemini、Perplexity、Qwen 等 AI 搜索产品逐渐成为新的流量入口，网站除了传统 SEO（搜索引擎优化）之外，还需要关注：

* AI Search Optimization（AISO）
* Generative Engine Optimization（GEO）
* AI Discoverability（AI 可发现性）

本项目通过自动化扫描网站结构、内容和技术实现，评估网站被 AI 检索、理解和引用的能力，并输出针对性的优化建议。

## 外部依赖与运行配置

服务通过环境变量读取外部 API 配置。当前后端主体扫描能力可以在不配置系统大脑 LLM 的情况下运行；如果需要搜索引擎收录校验，则必须配置 Kimi web_search。

### 必须依赖
kimi_web_search可以优化成免费的，但是缺点是搜索频率不能太高的searxng,具体实现是docker部署一个，用本地暴露接口注册成tools供llm调用

| 依赖 | 用途 | 配置 |
| --- | --- | --- |
| Go | 编译和启动后端服务 | 见 `go.mod` 中的 Go 版本 |
| Chromium / Chrome | 用于页面渲染对比检查 | 由 `chromedp` 调用本机浏览器能力 |
| Kimi API Key | Kimi web_search，用于 `site:domain` 收录校验 | `KIMI_API_KEY` |

### 可选依赖

| 依赖 | 用途 | 配置 |
| --- | --- | --- |
| OpenAI-compatible LLM | 系统大脑 LLM，用于 TDK、QA、品牌产品共现等语义复核 | `AVS_LLM_API_KEY`、`AVS_LLM_BASE_URL`、`AVS_LLM_MODEL` |

### 环境变量
在项目根目录创建配置 `.env` 文件，`start.sh` 会自动读取：

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `KIMI_API_KEY` | 空 | Kimi web_search API key，用于传统搜索引擎收录校验。目前 web_search 只适配 Kimi |
| `AVS_LLM_API_KEY` | 空 | 系统大脑 LLM API key，用于语义复核与判断。不配置时会跳过 LLM 语义复核 |
| `AVS_LLM_BASE_URL` | 空 | 系统大脑 LLM OpenAI-compatible endpoint |
| `AVS_LLM_MODEL` | 空 | 系统大脑 LLM 模型 |

## 启动方式
项目根目录提供了 `start.sh`，会自动读取 `.env`、编译后端二进制，并用 `nohup` 在后台启动服务。

```bash
./start.sh
```
启动后：
* 后端监听：`http://localhost:8080`
* 检查接口: `/api/sacn`
* 日志文件：`logs/ai-visibility-scanner.log`
* PID 文件：`tmp/ai-visibility-scanner.pid`


```
```

## Docker 状态

Docker 部署目前不可用，请不要使用 Dockerfile 作为生产或本地启动方式。当前推荐使用 `./start.sh` 或 `go run ./main.go` 启动后端。

## 项目目标

本项目主要回答三个问题：

### 1. AI 能否抓取到网站？

评估网站是否允许 AI 和搜索引擎访问。

### 2. AI 能否理解网站？

评估网站结构是否足够清晰，是否能够被 AI 正确理解。

### 3. AI 是否愿意引用网站内容？

评估网站内容质量、实体关联度和知识表达能力。
