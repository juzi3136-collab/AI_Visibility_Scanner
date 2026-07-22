# AI Visibility Scanner

AI Visibility Scanner 是一个使用 Go 开发的网站 AI 可见性诊断服务。它从可抓取性、页面结构、内容质量和品牌实体关联等维度分析网站，帮助判断网站是否容易被 AI 搜索引擎发现、理解和引用。

## 主要能力

- 检查 `robots.txt`、Sitemap 和 AI 爬虫访问策略
- 抓取并分析首页及站内页面，默认最多扫描 10 个页面
- 检查语义化 HTML、Schema.org 结构化数据和内容组织方式
- 对比启用与禁用 JavaScript 时的页面内容，识别客户端渲染风险
- 检查搜索引擎收录情况
- 使用兼容 OpenAI API 的模型复核标题、描述、问答内容和品牌实体相关性
- 输出按类别组织、包含评分、优先级和优化建议的 JSON 报告

## 技术栈

- Go 1.26
- Gin
- chromedp / Chromium
- OpenAI-compatible API
- Kimi Web Search

## 快速开始

### 环境要求

- Go 1.26 或更高版本
- Chrome 或 Chromium（用于页面渲染检查）

克隆项目：

```bash
git clone https://github.com/juzi3136-collab/AI_Visibility_Scanner.git
cd AI_Visibility_Scanner
```

在项目根目录创建 `.env`：

```dotenv
# 搜索引擎收录检查
KIMI_API_KEY=your_kimi_api_key

# 可选：语义分析模型，需兼容 OpenAI API
AVS_LLM_API_KEY=your_llm_api_key
AVS_LLM_BASE_URL=https://your-api.example.com/v1
AVS_LLM_MODEL=your-model-name
```

`.env` 已加入 `.gitignore`，请勿将真实密钥提交到仓库。

使用启动脚本编译并在后台运行：

```bash
chmod +x start.sh
./start.sh
```

也可以直接启动：

```bash
go run ./main.go
```

服务默认监听 `http://localhost:8080`。

## Docker 运行

构建并启动容器：

```bash
docker build -t ai-visibility-scanner .
docker run --rm -p 8080:8080 \
  -e KIMI_API_KEY="$KIMI_API_KEY" \
  -e AVS_LLM_API_KEY="$AVS_LLM_API_KEY" \
  -e AVS_LLM_BASE_URL="$AVS_LLM_BASE_URL" \
  -e AVS_LLM_MODEL="$AVS_LLM_MODEL" \
  ai-visibility-scanner
```

镜像中已安装 Chromium 和中文字体，可直接执行页面渲染检查。

## API

### 健康检查

```bash
curl http://localhost:8080/api/health
```

响应示例：

```json
{
  "message": "200",
  "data": {
    "status": "ok"
  }
}
```

### 扫描网站

```bash
curl -X POST http://localhost:8080/api/scan \
  -H 'Content-Type: application/json' \
  -d '{
    "website_url": "https://example.com",
    "company_name": "Example",
    "max_pages": 10
  }'
```

请求参数：

| 参数 | 必填 | 说明 |
| --- | --- | --- |
| `website_url` | 是 | 要扫描的网站地址，建议包含 `https://` |
| `company_name` | 否 | 公司或品牌名称，用于实体相关性分析 |
| `max_pages` | 否 | 最多抓取的页面数；不传或小于等于 0 时默认为 10 |

成功响应中的 `data.report` 包含完整扫描报告。每项诊断结果包括评分、优先级、检查结果和优化建议。

## 配置说明

| 环境变量 | 是否必填 | 用途 |
| --- | --- | --- |
| `KIMI_API_KEY` | 按需 | 调用 Kimi Web Search 检查搜索引擎收录情况 |
| `AVS_LLM_API_KEY` | 按需 | 调用语义分析模型 |
| `AVS_LLM_BASE_URL` | 按需 | OpenAI-compatible API 地址 |
| `AVS_LLM_MODEL` | 按需 | 语义分析模型名称 |

未配置相应 API 时，依赖该 API 的检查可能被跳过或返回不可用结果；网站抓取和本地规则检查仍可执行。

## 项目结构

```text
.
├── api/                    # API 请求与响应模型
├── internal/
│   ├── ai/workflow/        # 扫描工作流与外部模型调用
│   ├── checker/            # 各类可见性检查器
│   ├── config/             # 环境配置
│   ├── controller/         # HTTP 路由与控制器
│   ├── crawler/            # 页面发现、抓取和内容提取
│   ├── evaluator/          # 语义诊断与报告生成
│   └── model/              # 领域模型
├── utility/middleware/     # HTTP 中间件
├── Dockerfile
├── main.go
└── start.sh
```

## 本地验证

```bash
go test ./...
go build ./...
```

## 注意事项

- 请仅扫描你有权访问和测试的网站，并遵守目标网站的服务条款及抓取策略。
- 扫描时间取决于页面数量、目标站点响应速度和外部 API 响应速度。
- `start.sh` 会在 `bin/`、`logs/` 和 `tmp/` 中生成本地运行文件，这些目录不会提交到 Git。

## License

本项目暂未声明开源许可证。除非仓库所有者另行授权，否则默认保留所有权利。
