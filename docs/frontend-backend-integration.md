# 前后端接口字段说明

本文档只说明前端调用后端时需要传什么字段，以及后端会返回什么字段。

## 1. API Base URL

本地联调默认：

```text
http://localhost:8080/api
```

## 2. 健康检查

### 请求

```http
GET /api/health
```

### 成功响应

```json
{
  "message": "200",
  "data": {
    "status": "ok"
  }
}
```

## 3. 发起扫描

### 请求

```http
POST /api/scan
Content-Type: application/json
```

### 请求字段

```json
{
  "website_url": "https://example.com",
  "company_name": "Example",
  "max_pages": 10
}
```

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `website_url` | string | 是 | 待扫描官网地址 |
| `company_name` | string | 否 | 公司名或品牌名 |
| `max_pages` | number | 否 | 最多抓取页面数，不传时后端默认使用 10 |

### 成功响应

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
              "recommendation_summary": "确保 robots.txt 声明 sitemap，并让 sitemap.xml 返回 200。",
              "result": "检测结果说明",
              "recommendation": "完整优化建议"
            }
          ]
        }
      ]
    }
  }
}
```

### 失败响应

```json
{
  "message": "错误说明",
  "data": null
}
```

## 4. report 字段

`data.report` 是完整扫描报告。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `website_url` | string | 前端提交的原始官网地址 |
| `normalized_url` | string | 后端标准化后的 URL |
| `domain` | string | 域名 |
| `company_name` | string | 公司名或品牌名 |
| `scanned_at` | string | 扫描时间 |
| `report` | array | 分组后的检测结果 |

## 5. report[].diagnostics 字段

每个 `diagnostics` 项代表一个检测项。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | string | 检测项唯一 ID |
| `name` | string | 检测项名称 |
| `score` | number | 检测项得分，0-100 |
| `priority` | string | 优先级，取值 `P0` / `P1` / `P2` / `P3` |
| `recommendation_summary` | string | 一句话优化建议摘要，可能为空 |
| `result` | string | 检测结果说明 |
| `recommendation` | string | 完整优化建议，可能为空 |

## 6. priority 取值

| priority | 含义 |
| --- | --- |
| `P0` | 必须先处理 |
| `P1` | 建议优先处理 |
| `P2` | 后续优化 |
| `P3` | 表现良好，保持观察 |

说明：

- 允许多个检测项同时是同一个优先级。
- 前端只展示后端返回的 `priority`，不需要自行计算。

## 7. 前端字段映射建议

```js
const report = json?.data?.report || json?.data?.Report || json?.report;

const diagnostics = (report.report || []).flatMap((group) =>
  (group.diagnostics || []).map((item) => ({
    id: item.id,
    title: item.name || item.id,
    score: item.score,
    priority: item.priority || "",
    result: item.result || "",
    recommendationSummary: item.recommendation_summary || "",
    recommendation: item.recommendation || "",
    category: group.name || "诊断项"
  }))
);
```

## 8. 当前可能返回的检测项 ID

| id | 名称 |
| --- | --- |
| `ai_crawler_protocol` | AI 专属爬虫协议监测 |
| `csr_ssr_detection` | 客户端渲染 CSR vs 服务端渲染 SSR 检测 |
| `search_engine_indexing` | 传统搜索引擎收录校验 |
| `schema_org_structured_data` | Schema.org 结构化数据校验 |
| `semantic_html_structure` | 语义化 HTML 标签分析 |
| `brand_product_cooccurrence` | 品牌词与产品词共现率 |
| `content_hub_detection` | 语料中心监测 |
| `tdk_alignment` | TDK 匹配度 |
| `qa_format_density` | QA 格式密度 |

