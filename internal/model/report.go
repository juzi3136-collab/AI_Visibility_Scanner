package model

import "time"

const (
	ReportGroupCrawlability   = "可抓取性与 AI 协议"
	ReportGroupReadability    = "AI 可读性与结构"
	ReportGroupContentQuality = "内容质量与实体相关性"
)

type Report struct {
	WebsiteURL    string        `json:"website_url"`
	NormalizedURL string        `json:"normalized_url"`
	Domain        string        `json:"domain"`
	CompanyName   string        `json:"company_name"`
	ScannedAt     time.Time     `json:"scanned_at"`
	Report        []ReportGroup `json:"report"`
}

type ReportGroup struct {
	Name        string       `json:"name"`
	Diagnostics []ReportItem `json:"diagnostics"`
}

type ReportItem struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	Score                 int    `json:"score"`
	Priority              string `json:"priority"`
	RecommendationSummary string `json:"recommendation_summary,omitempty"`
	Result                string `json:"result"`
	Recommendation        string `json:"recommendation,omitempty"`
}

func NewReport(ctx *ScanContext) *Report {
	return &Report{
		WebsiteURL:    ctx.Input.WebsiteURL,
		NormalizedURL: ctx.NormalizedURL,
		Domain:        ctx.Domain,
		CompanyName:   ctx.Input.CompanyName,
		ScannedAt:     time.Now(),
	}
}

func (r *Report) AppendGroup(name string, items ...ReportItem) {
	// 按分组追加诊断项；如果分组已存在，就把诊断项合并到原分组里。
	if r == nil {
		return
	}
	for idx := range r.Report {
		if r.Report[idx].Name == name {
			upsertReportItems(&r.Report[idx].Diagnostics, items...)
			return
		}
	}
	group := ReportGroup{Name: name}
	upsertReportItems(&group.Diagnostics, items...)
	r.Report = append(r.Report, group)
}

func upsertReportItems(items *[]ReportItem, nextItems ...ReportItem) {
	// 批量合并诊断项，实际去重/覆盖逻辑交给 upsertReportItem。
	for _, next := range nextItems {
		upsertReportItem(items, next)
	}
}

func upsertReportItem(items *[]ReportItem, next ReportItem) {
	next.Priority = ReportItemPriority(next.ID, next.Score)
	// 如果已有相同 ID 的诊断项，就用新的结果覆盖旧的；否则追加到列表末尾
	for idx := range *items {
		if (*items)[idx].ID == next.ID {
			(*items)[idx] = next
			return
		}
	}
	*items = append(*items, next)
}

func ReportItemPriority(id string, score int) string {
	switch {
	case id == "ai_crawler_protocol" && score <= 50:
		return "P0"
	case id == "csr_ssr_detection" && score <= 50:
		return "P0"
	case id == "search_engine_indexing" && score <= 30:
		return "P1"
	case id == "schema_org_structured_data" && score <= 30:
		return "P1"
	case score <= 30:
		return "P0"
	case score <= 60:
		return "P1"
	case score <= 80:
		return "P2"
	default:
		return "P3"
	}
}
