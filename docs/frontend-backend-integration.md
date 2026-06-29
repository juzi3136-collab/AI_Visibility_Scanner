# 前后端联调说明

本文档用于 AI Visibility Scanner 的本地前后端联调，覆盖启动方式、接口约定、请求示例、返回字段和常见问题排查。

## 1. 联调目标

前端通过后端 API 发起官网扫描请求，后端返回结构化扫描报告，前端完成报告展示。

当前联调重点：

- 前端可以连接后端健康检查接口。
- 前端可以提交扫描参数。
- 后端可以返回 `report` 数据。
- 每个检测项 `diagnostics` 中包含 `priority` 字段。
- 前端可以展示检测项优先级标签，例如 `P0`、`P1`、`P2`、`P3`。

## 2. 本地启动

### 2.1 启动后端

在项目根目录执行：

```bash
./start.sh
```

启动成功后，后端监听：

```text
http://localhost:8080
```

健康检查地址：

```text
http://localhost:8080/api/health
```

日志文件：

```text
logs/ai-visibility-scanner.log
```

PID 文件：

```text
tmp/ai-visibility-scanner.pid
```

如果不想后台启动，也可以直接运行：

```bash
go run ./main.go
```

### 2.2 打开前端

前端是静态页面，可以直接在浏览器打开：

```text
Frontend/index.html
```

页面中的 API Base URL 默认应使用：

```text
http://localhost:8080/api
```

如果后端端口或部署地址变化，需要在前端输入框里同步修改 API Base URL。

## 3. 环境变量

后端会读取项目根目录下的 `.env` 文件。

常用配置：

```bash
KIMI_API_KEY=
AVS_LLM_API_KEY=
AVS_LLM_BASE_URL=
AVS_LLM_MODEL=
```

说明：

- 不配置 `AVS_LLM_API_KEY` 时，LLM 语义复核会跳过。
- 不配置 `KIMI_API_KEY` 时，搜索引擎收录校验会跳过或返回未配置提示。
- 主体扫描流程仍可在不配置 LLM 的情况下运行。

## 4. API 约定

### 4.1 健康检查

请求：

```http
GET /api/health
```

示例：

```bash
curl http://localhost:8080/api/health
```

成功响应：

```json
{
  "message": "200",
  "data": {
    "status": "ok"
  }
}
```

前端用途：

- 点击健康检查按钮。
- 判断 API 是否在线。
- 显示 `API 正常` 或 `API 未连接`。

### 4.2 发起扫描

请求：

```http
POST /api/scan
Content-Type: application/json
```

请求体：

```json
{
  "website_url": "https://example.com",
  "company_name": "Example",
  "max_pages": 10
}
```

字段说明：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `website_url` | string | 是 | 待扫描官网地址 |
| `company_name` | string | 否 | 公司或品牌名，用于语义判断和品牌词分析 |
| `max_pages` | number | 否 | 最多抓取页面数，不传时后端默认使用 10 |

curl 示例：

```bash
curl -X POST http://localhost:8080/api/scan \
  -H 'Content-Type: application/json' \
  -d '{
    "website_url": "https://example.com",
    "company_name": "Example",
    "max_pages": 10
  }'
```

成功响应结构：

```json
{
  "message": "200",
  "data": {
    "report": {
      "website_url": "https://example.com",
      "normalized_url": "https://example.com",
      "domain": "example.com",
      "company_name": "Example",
      "scanned_at": "2026-06-29T00:00:00Z",
      "report": [
        {
          "name": "可抓取性与 AI 协议",
          "diagnostics": [
            {
              "id": "ai_crawler_protocol",
              "name": "AI 专属爬虫协议监测",
              "score": 50,
              "priority": "P0",
              "result": "检测结果说明",
              "recommendation": "优化建议"
            }
          ]
        }
      ]
    }
  }
}
```

失败响应结构：

```json
{
  "message": "错误说明",
  "data": null
}
```

常见失败：

- `website_url` 为空。
- 首页不可读。
- 目标网站阻断访问。
- 本地 Chrome/Chromium 不可用，导致渲染对比失败。
- 外部 API 配置错误，导致 LLM 或搜索校验失败。

## 5. priority 字段约定

每个检测项都会返回 `priority` 字段。

优先级取值：

| priority | 含义 | 前端建议展示 |
| --- | --- | --- |
| `P0` | 必须先处理 | 红色标签 |
| `P1` | 建议优先处理 | 黄色标签 |
| `P2` | 后续优化 | 蓝色标签 |
| `P3` | 表现良好，保持观察 | 绿色标签 |

允许多个检测项拥有相同优先级。例如一次扫描中可以同时出现多个 `P0`。

当前后端规则：

| 条件 | priority |
| --- | --- |
| `ai_crawler_protocol` 分数 `<= 50` | `P0` |
| `csr_ssr_detection` 分数 `<= 50` | `P0` |
| `search_engine_indexing` 分数 `<= 30` | `P1` |
| `schema_org_structured_data` 分数 `<= 30` | `P1` |
| 普通检测项分数 `<= 30` | `P0` |
| 普通检测项分数 `<= 60` | `P1` |
| 普通检测项分数 `<= 80` | `P2` |
| 普通检测项分数 `> 80` | `P3` |

前端不需要重新计算优先级，只需要读取后端返回的 `item.priority` 并展示。

## 6. 前端数据适配

前端从接口响应中读取：

```js
const report = json?.data?.report || json?.data?.Report || json?.report;
```

然后将后端分组报告转换为前端诊断列表：

```js
const diagnostics = groups.flatMap((group) =>
  (group.diagnostics || []).map((item) => ({
    id: item.id,
    title: item.name || item.title || item.id,
    description: item.result || item.description || "暂无说明。",
    recommendation: item.recommendation || "",
    score: item.score,
    priority: item.priority || "",
    category: group.name || "诊断项"
  }))
);
```

联调时需要确认：

- `json.data.report` 存在。
- `report.report` 是数组。
- 每个 `group.diagnostics` 是数组。
- 每个诊断项包含 `id`、`name`、`score`、`priority`、`result`。
- 前端诊断卡片头部显示了 `priority` 标签。

## 7. 联调检查清单

### 7.1 后端检查

1. 后端服务已启动。
2. `curl http://localhost:8080/api/health` 返回 `status: ok`。
3. `curl -X POST http://localhost:8080/api/scan` 可以返回 `data.report`。
4. 返回的每个 `diagnostics` 项包含 `priority`。
5. 控制台或日志中没有 panic。

### 7.2 前端检查

1. 浏览器可以打开 `Frontend/index.html`。
2. API Base URL 为 `http://localhost:8080/api`。
3. 点击健康检查后显示 `API 正常`。
4. 输入官网地址后可以发起扫描。
5. 扫描中按钮进入 loading 状态。
6. 扫描完成后报告标题、综合分、风险项、诊断项正常展示。
7. 每个诊断项卡片显示 `P0/P1/P2/P3` 标签。
8. 如果接口失败，页面显示错误信息。

## 8. 推荐联调用例

### 8.1 基础连通性

使用一个可访问的网站：

```json
{
  "website_url": "https://example.com",
  "company_name": "Example",
  "max_pages": 3
}
```

预期：

- 后端返回 200。
- 前端可以渲染报告。
- 检测项包含优先级标签。

### 8.2 参数校验

请求体：

```json
{
  "website_url": "",
  "company_name": "",
  "max_pages": 10
}
```

预期：

- 后端返回 400。
- 前端展示错误信息。

### 8.3 不配置 LLM

`.env` 中不配置：

```bash
AVS_LLM_API_KEY=
```

预期：

- 后端主体扫描仍可运行。
- LLM 相关语义复核可能跳过或使用基础检测结果。
- 前端不应因为 LLM 未启用而报错。

### 8.4 不配置 Kimi

`.env` 中不配置：

```bash
KIMI_API_KEY=
```

预期：

- 搜索引擎收录校验返回未配置提示。
- 报告仍然可以展示。
- 前端不应因为搜索校验跳过而报错。

## 9. 常见问题排查

### 9.1 前端显示 API 未连接

检查：

```bash
curl http://localhost:8080/api/health
```

如果 curl 失败：

- 确认后端是否启动。
- 查看 `logs/ai-visibility-scanner.log`。
- 检查 8080 端口是否被占用。

如果 curl 成功但前端失败：

- 检查前端 API Base URL 是否为 `http://localhost:8080/api`。
- 检查浏览器控制台是否有跨域错误。
- 当前后端已启用 CORS 中间件，正常情况下不应出现跨域阻断。

### 9.2 扫描接口返回首页不可读

可能原因：

- 输入的网址不可访问。
- 目标网站阻断服务器或无头浏览器访问。
- 目标网站证书、跳转或 DNS 异常。
- 本地网络无法访问目标站点。

建议：

```bash
curl -I https://目标域名
```

确认目标站点本地可访问后再重新扫描。

### 9.3 渲染检测失败

可能原因：

- 本机没有可用的 Chrome/Chromium。
- 无头浏览器启动失败。
- 目标页面资源加载过慢。
- 目标站点阻断自动化浏览器。

结果影响：

- `csr_ssr_detection` 可能返回较低分或失败说明。
- 报告仍应正常展示。

### 9.4 前端没有显示 priority

检查后端返回数据：

```bash
curl -X POST http://localhost:8080/api/scan \
  -H 'Content-Type: application/json' \
  -d '{"website_url":"https://example.com","max_pages":3}'
```

确认响应中是否有：

```json
"priority": "P0"
```

如果后端有、前端没有：

- 检查浏览器是否缓存了旧版 `Frontend/app.js`。
- 强制刷新页面。
- 打开浏览器控制台检查 `state.report.diagnostics`。

如果后端没有：

- 确认后端代码已重新编译或重启。
- 使用 `./start.sh` 后，如果旧进程仍在运行，需要先停止旧 PID 后再启动。

## 10. 停止后端

如果使用 `./start.sh` 后台启动，可以执行：

```bash
kill "$(cat tmp/ai-visibility-scanner.pid)"
rm -f tmp/ai-visibility-scanner.pid
```

再次启动：

```bash
./start.sh
```

## 11. 联调完成标准

满足以下条件即可认为本轮前后端联调通过：

- 健康检查接口正常。
- 扫描接口正常返回结构化报告。
- 前端可以完成一次扫描并渲染报告。
- 所有诊断项展示优先级。
- 多个同级优先级可以同时展示。
- 接口错误时前端能给出明确错误提示。
