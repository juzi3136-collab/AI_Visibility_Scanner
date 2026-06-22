package v1

import "AI_Visibility_Scanner/internal/model"

type ScanReq struct {
	WebsiteURL  string `json:"website_url" binding:"required"` // 待扫描官网地址
	CompanyName string `json:"company_name,omitempty"`         // 公司/品牌名，用于 TDK 和实体相关性分析
	MaxPages    int    `json:"max_pages,omitempty"`            // 最多抓取页面数
}

type ScanRes struct {
	Report *model.Report `json:"report"` // 完整扫描报告
}
