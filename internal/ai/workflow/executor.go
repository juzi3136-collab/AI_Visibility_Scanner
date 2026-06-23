package workflow

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"AI_Visibility_Scanner/internal/checker"
	"AI_Visibility_Scanner/internal/crawler"
	"AI_Visibility_Scanner/internal/evaluator"
	"AI_Visibility_Scanner/internal/model"
)

type Executor struct {
	Fetcher    *crawler.Fetcher // HTTP 抓取器
	LLMAPIKey  string           // LLM API 密钥
	LLMBaseURL string           // LLM 基础地址
	LLMEnabled bool             // 是否启用 LLM
	LLMModel   string           // LLM 模型名
	LLMTimeout time.Duration    // LLM 请求超时时间
}

func NewExecutor() Executor {
	return Executor{Fetcher: crawler.NewFetcher()}
}

func (e Executor) Execute(ctx context.Context, scanCtx *model.ScanContext) error {
	//标准化url
	site, err := crawler.NormalizeWebsiteURL(scanCtx.Input.WebsiteURL)
	if err != nil {
		return err
	}
	//SSRF防护
	if err := e.Fetcher.Guard.Validate(ctx, site); err != nil {
		return err
	}
	//初始化扫描上下文和报告
	scanCtx.NormalizedURL = site.String()
	scanCtx.Domain = site.Hostname()
	scanCtx.Report = model.NewReport(scanCtx)

	//抓取robot.txt 生成Robot_Report
	scanCtx.Robots = crawler.FetchRobots(ctx, e.Fetcher, site)
	crawlabilityReports := []model.ReportItem{
		checker.AnalyzeAICrawlerProtocol(scanCtx.Robots),
	}
	scanCtx.Report.AppendGroup(model.ReportGroupCrawlability, crawlabilityReports...)

	//读取sitemaps里允许读取的文件
	scanCtx.Sitemap = crawler.FetchSitemap(ctx, e.Fetcher, site, scanCtx.Robots)

	//抓取首页，作为后续页面发现入口
	homepageURL := *site
	homepage := e.Fetcher.Fetch(ctx, &homepageURL)
	scanCtx.Homepage = homepage
	if homepage.Error != "" || homepage.StatusCode < 200 || homepage.StatusCode >= 400 {
		return fmt.Errorf("首页不可读：%s", homepage.Error)
	}

	//对比 JS 开启和禁用后的页面渲染结果
	scanCtx.Rendering = crawler.CompareRendering(ctx, e.Fetcher.Guard, &homepageURL, e.Fetcher.UserAgent)

	//发现、抓取并抽取页面内容
	scanCtx.DiscoveredURLs = crawler.DiscoverPages(site, scanCtx.Sitemap.DiscoveredURLs, homepage.Body, scanCtx.Input.MaxPages)
	scanCtx.FetchedPages = e.fetchPages(ctx, scanCtx.DiscoveredURLs)
	scanCtx.PageExtracts = extractPages(scanCtx.FetchedPages)

	//search 搜索收录条数（kimi web_search）和渲染能力分析
	llmClient, llmConfigured := e.newLLMClient()
	crawlabilityReports = append(crawlabilityReports,
		checker.AnalyzeSearchIndex(ctx, checker.SearchIndexInput{
			Domain:              scanCtx.Domain,
			WebSearch:           llmClient,
			WebSearchConfigured: llmConfigured,
		}),
		checker.AnalyzeRendering(scanCtx.Rendering),
	)
	scanCtx.Report.AppendGroup(model.ReportGroupCrawlability, crawlabilityReports...)

	//可读性分析：Schema、语义化 HTML、TDK 匹配度
	tdkReport := checker.AnalyzeTDK(scanCtx.PageExtracts, scanCtx.Input.CompanyName)
	readabilityReports := []model.ReportItem{
		checker.AnalyzeSchemaOrg(scanCtx.PageExtracts),
		checker.AnalyzeSemanticHTML(scanCtx.PageExtracts),
		tdkReport,
	}
	scanCtx.Report.AppendGroup(model.ReportGroupReadability, readabilityReports...)

	//内容质量分析：问答密度、品牌产品共现、内容中心
	cooccurrenceReport := checker.AnalyzeBrandProductCooccurrence(scanCtx.PageExtracts, scanCtx.Input.CompanyName)
	contentReports := []model.ReportItem{
		checker.AnalyzeQADensity(scanCtx.PageExtracts),
		cooccurrenceReport,
		checker.AnalyzeContentHub(scanCtx.PageExtracts, scanCtx.DiscoveredURLs),
	}
	scanCtx.Report.AppendGroup(model.ReportGroupContentQuality, contentReports...)

	//使用 LLM 复核语义类报告
	updated, err := e.evaluateSemanticReportsWithLLM(ctx, scanCtx, []model.ReportItem{tdkReport, cooccurrenceReport})
	if err != nil {
		return err
	}
	//写回 LLM 更新后的报告项
	for _, item := range updated {
		switch item.ID {
		case "tdk_alignment":
			scanCtx.Report.AppendGroup(model.ReportGroupReadability, item)
		case "brand_product_cooccurrence":
			scanCtx.Report.AppendGroup(model.ReportGroupContentQuality, item)
		}
	}

	return nil
}

func (e Executor) fetchPages(ctx context.Context, urls []string) []model.FetchedPage {
	// 顺序抓取页面，仅保留成功且有 HTML body 的结果。
	pages := make([]model.FetchedPage, 0, len(urls))
	for _, raw := range urls {
		parsed, err := url.Parse(raw)
		if err != nil {
			pages = append(pages, model.FetchedPage{URL: raw, Error: err.Error(), FetchedAt: time.Now()})
			continue
		}
		page := e.Fetcher.Fetch(ctx, parsed) // Fetch 内部仍会做 SSRF 校验。
		if page.StatusCode >= 200 && page.StatusCode < 400 && page.Body != "" {
			pages = append(pages, page)
		}
	}
	return pages
}

func extractPages(pages []model.FetchedPage) []model.PageExtract {
	// 对成功抓取的页面做 HTML 抽取。
	extracts := make([]model.PageExtract, 0, len(pages))
	for _, page := range pages {
		if page.Body == "" || page.Error != "" {
			continue
		}
		extracts = append(extracts, crawler.ExtractPage(page))
	}
	return extracts
}

func (e Executor) evaluateSemanticReportsWithLLM(ctx context.Context, scanCtx *model.ScanContext, baseReports []model.ReportItem) ([]model.ReportItem, error) {
	if !e.llmConfigured() {
		return nil, nil
	}

	client, _ := e.newLLMClient()
	reports, err := evaluator.AnalyzeSemanticReportsWithLLM(ctx, evaluator.SemanticReportInput{
		Domain:       scanCtx.Domain,
		CompanyName:  scanCtx.Input.CompanyName,
		BaseReports:  baseReports,
		PageExtracts: scanCtx.PageExtracts,
		LLM:          client,
	})
	if err != nil {
		return nil, err
	}
	return reports, nil
}

func (e Executor) newLLMClient() (evaluator.Client, bool) {
	if !e.llmConfigured() {
		return evaluator.Client{}, false
	}
	// evaluator.Client 同时支持普通 JSON 生成和 Kimi web-search。
	return evaluator.NewClient(evaluator.ClientOptions{
		APIKey:  e.LLMAPIKey,
		BaseURL: e.LLMBaseURL,
		Model:   e.LLMModel,
		Timeout: e.LLMTimeout,
	}), true
}

func (e Executor) llmConfigured() bool {
	return e.LLMEnabled && e.LLMAPIKey != "" && e.LLMModel != "" && e.LLMBaseURL != ""
}
