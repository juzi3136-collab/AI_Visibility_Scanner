package model

type ScanRequest struct {
	WebsiteURL  string `json:"website_url"`
	CompanyName string `json:"company_name,omitempty"`
	MaxPages    int    `json:"max_pages,omitempty"`
}

type ScanContext struct {
	Input          ScanRequest
	NormalizedURL  string
	Domain         string
	Robots         RobotsResult
	Sitemap        SitemapResult
	Homepage       FetchedPage         // 首页抓取结果
	DiscoveredURLs []string            // 发现的待扫描 URL
	FetchedPages   []FetchedPage       // 已抓取页面
	PageExtracts   []PageExtract       // 页面抽取结果
	Rendering      RenderingComparison // JS 开启/禁用后的渲染对比
	Report         *Report
}
