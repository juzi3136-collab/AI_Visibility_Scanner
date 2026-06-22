package model

import "time"

const (
	ReportGroupCrawlability   = "可抓取性与 AI 协议"
	ReportGroupReadability    = "AI 可读性与结构"
	ReportGroupContentQuality = "内容质量与实体相关性"
)

type Report struct {
	WebsiteURL    string        `json:"website_url"`    // 原始官网地址
	NormalizedURL string        `json:"normalized_url"` // 规范化后的官网地址
	Domain        string        `json:"domain"`         // 官网域名
	CompanyName   string        `json:"company_name"`   // 公司/品牌名
	ScannedAt     time.Time     `json:"scanned_at"`     // 扫描时间
	Report        []ReportGroup `json:"report"`         // 按业务维度分组后的诊断报告
}

type ReportGroup struct {
	Name        string       `json:"name"`        // 分组名称
	Diagnostics []ReportItem `json:"diagnostics"` // 分组下的诊断项
}

type ReportItem struct {
	ID             string `json:"id"`                       // 诊断项唯一 ID
	Name           string `json:"name"`                     // 诊断名称
	Score          int    `json:"score"`                    // 诊断分数
	Result         string `json:"result"`                   // 诊断结果
	Recommendation string `json:"recommendation,omitempty"` // 优化建议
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
	for _, next := range nextItems {
		upsertReportItem(items, next)
	}
}

func upsertReportItem(items *[]ReportItem, next ReportItem) {
	for idx := range *items {
		if (*items)[idx].ID == next.ID {
			(*items)[idx] = next
			return
		}
	}
	*items = append(*items, next)
}
