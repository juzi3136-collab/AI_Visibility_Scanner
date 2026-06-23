package model

type ScanRequest struct {
	WebsiteURL  string `json:"website_url"`
	CompanyName string `json:"company_name,omitempty"`
	MaxPages    int    `json:"max_pages,omitempty"`
}

type ScanContext struct {
	Input          ScanRequest         //输入
	NormalizedURL  string              //标准化url
	Domain         string              //域名
	Robots         RobotsResult        // robots.txt 抓取结果
	Sitemap        SitemapResult       // sitemap 抓取结果
	Homepage       FetchedPage         // 首页抓取结果
	DiscoveredURLs []string            // 发现的待扫描 URL
	FetchedPages   []FetchedPage       // 已抓取页面
	PageExtracts   []PageExtract       // 页面抽取结果
	Rendering      RenderingComparison // JS 开启/禁用后的渲染对比
	Report         *Report
}
