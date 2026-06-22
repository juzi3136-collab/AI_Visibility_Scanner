package model

type ScanRequest struct {
	WebsiteURL  string `json:"website_url"`            // 待扫描官网地址
	CompanyName string `json:"company_name,omitempty"` // 公司/品牌名
	MaxPages    int    `json:"max_pages,omitempty"`    // 最多扫描页面数
}

type ScanContext struct {
	Input          ScanRequest   // 原始请求
	NormalizedURL  string        // 规范化后的官网 URL
	Domain         string        // 官网域名
	Robots         RobotsResult  // robots.txt 抓取结果
	Sitemap        SitemapResult // sitemap 抓取结果
	Homepage       FetchedPage   // 首页抓取结果
	DiscoveredURLs []string      // 发现的待扫描 URL
	FetchedPages   []FetchedPage // 已抓取页面
	PageExtracts   []PageExtract // 页面抽取结果
	Report         *Report       // 最终报告
}
