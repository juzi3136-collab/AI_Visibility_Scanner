package workflow

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"time"

	"AI_Visibility_Scanner/internal/checker"
	"AI_Visibility_Scanner/internal/crawler"
	"AI_Visibility_Scanner/internal/evaluator"
	"AI_Visibility_Scanner/internal/model"
)

type Executor struct {
	Fetcher          *crawler.Fetcher
	SemanticLLM      SemanticLLMRunner
	WebSearch        WebSearchRunner
	FetchConcurrency int
}

const defaultFetchConcurrency = 4

func NewExecutor() Executor {
	return Executor{
		Fetcher:          crawler.NewFetcher(),
		FetchConcurrency: defaultFetchConcurrency,
	}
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

	//抓取 robots.txt，解析出协议规则和 sitemap
	scanCtx.Robots = crawler.FetchRobots(ctx, e.Fetcher, site)

	//解析robots.Sitemaps里面的url
	scanCtx.Sitemap = crawler.FetchSitemap(ctx, e.Fetcher, site, scanCtx.Robots)

	//生成 robots + sitemap 协议报告。
	crawlabilityReports := []model.ReportItem{
		checker.AnalyzeAICrawlerProtocol(scanCtx.Robots, scanCtx.Sitemap),
	}
	scanCtx.Report.AppendGroup(model.ReportGroupCrawlability, crawlabilityReports...)

	//页面抓取
	homepageURL := *site
	homepage := e.Fetcher.Fetch(ctx, &homepageURL) //首页抓取
	scanCtx.Homepage = homepage
	if homepage.Error != "" || homepage.StatusCode < 200 || homepage.StatusCode >= 400 {
		return fmt.Errorf("首页不可读：%s", fetchedPageError(homepage))
	}
	scanCtx.DiscoveredURLs = crawler.DiscoverPages(site, scanCtx.Sitemap.DiscoveredURLs, homepage.Body, scanCtx.Input.MaxPages) //页面发现
	otherURLs := excludeURL(scanCtx.DiscoveredURLs, homepage.URL)                                                               //避免首页重复
	scanCtx.FetchedPages = append([]model.FetchedPage{homepage}, e.fetchPages(ctx, otherURLs)...)                               //多页面顺序抓取

	//对比 JS 开启和禁用后的页面渲染结果
	scanCtx.Rendering = crawler.CompareRendering(ctx, e.Fetcher.Guard, &homepageURL, e.Fetcher.UserAgent)
	scanCtx.Report.AppendGroup(model.ReportGroupCrawlability, checker.AnalyzeRendering(scanCtx.Rendering))

	// 基于 HTML 解析器做页面结构化抽取。
	scanCtx.PageExtracts = extractPages(scanCtx.FetchedPages)

	//search 搜索收录条数（kimi web_search）
	scanCtx.Report.AppendGroup(model.ReportGroupCrawlability,
		checker.AnalyzeSearchIndex(ctx, checker.SearchIndexInput{
			Domain:              scanCtx.Domain,
			WebSearch:           e.WebSearch,
			WebSearchConfigured: e.WebSearch.Enabled(),
		}),
	)

	//可读性分析：Schema、语义化 HTML。
	readabilityReports := []model.ReportItem{
		checker.AnalyzeSchemaOrg(scanCtx.PageExtracts),
		checker.AnalyzeSemanticHTML(scanCtx.PageExtracts),
	}
	scanCtx.Report.AppendGroup(model.ReportGroupReadability, readabilityReports...)

	//内容质量分析
	cooccurrenceReport := checker.AnalyzeBrandProductCooccurrence(scanCtx.PageExtracts, scanCtx.Input.CompanyName)
	contentReports := []model.ReportItem{
		cooccurrenceReport,
		checker.AnalyzeContentHub(scanCtx.Sitemap, scanCtx.DiscoveredURLs),
	}
	scanCtx.Report.AppendGroup(model.ReportGroupContentQuality, contentReports...)

	// LLM 生成 TDK、QA、品牌词与产品词共现，并统一补齐所有报告项的优化建议。
	updated, err := e.evaluateSemanticReportsWithLLM(ctx, scanCtx, reportItems(scanCtx.Report))
	if err != nil {
		return err
	}
	for _, item := range updated {
		switch item.ID {
		case "tdk_alignment":
			scanCtx.Report.AppendGroup(model.ReportGroupReadability, item)
		case "qa_format_density":
			scanCtx.Report.AppendGroup(model.ReportGroupContentQuality, item)
		case "brand_product_cooccurrence":
			scanCtx.Report.AppendGroup(model.ReportGroupContentQuality, item)
		default:
			scanCtx.Report.AppendGroup(reportGroupNameByItemID(scanCtx.Report, item.ID), item)
		}
	}

	return nil
}

func (e Executor) fetchPages(ctx context.Context, urls []string) []model.FetchedPage {
	// 受控并发抓取页面，并按输入 URL 顺序写回结果，避免后续报告顺序不稳定。
	pages := make([]model.FetchedPage, len(urls))
	if len(urls) == 0 {
		return pages
	}

	workerCount := e.FetchConcurrency
	if workerCount <= 0 {
		workerCount = defaultFetchConcurrency
	}
	if workerCount > len(urls) {
		workerCount = len(urls)
	}

	type fetchJob struct {
		index int
		raw   string
	}

	jobs := make(chan fetchJob)
	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				pages[job.index] = e.fetchPage(ctx, job.raw)
			}
		}()
	}

	for index, raw := range urls {
		select {
		case <-ctx.Done():
			pages[index] = model.FetchedPage{URL: raw, Error: ctx.Err().Error(), FetchedAt: time.Now()}
		case jobs <- fetchJob{index: index, raw: raw}:
		}
	}
	close(jobs)
	wg.Wait()
	return pages
}

func (e Executor) fetchPage(ctx context.Context, raw string) model.FetchedPage {
	parsed, err := url.Parse(raw)
	if err != nil {
		return model.FetchedPage{URL: raw, Error: err.Error(), FetchedAt: time.Now()}
	}
	return e.Fetcher.Fetch(ctx, parsed) // Fetch 内部仍会做 SSRF 校验。
}

func fetchedPageError(page model.FetchedPage) string {
	if page.Error != "" {
		return page.Error
	}
	if page.StatusCode > 0 {
		return fmt.Sprintf("HTTP 状态码 %d", page.StatusCode)
	}
	return "无响应内容"
}

func excludeURL(urls []string, excluded string) []string {
	excludedKey := comparableURLKey(excluded)
	filtered := make([]string, 0, len(urls))
	for _, raw := range urls {
		if comparableURLKey(raw) == excludedKey {
			continue
		}
		filtered = append(filtered, raw)
	}
	return filtered
}

func comparableURLKey(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if parsed.Path == "" {
		parsed.Path = "/"
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String()
}

// 对成功抓取的页面做 HTML 抽取 结构化
func extractPages(pages []model.FetchedPage) []model.PageExtract {
	extracts := make([]model.PageExtract, 0, len(pages))
	for _, page := range pages {
		if page.Body == "" || page.Error != "" {
			continue
		}
		extracts = append(extracts, crawler.ExtractPage(page))
	}
	return extracts
}

func reportItems(report *model.Report) []model.ReportItem {
	if report == nil {
		return nil
	}
	var items []model.ReportItem
	for _, group := range report.Report {
		items = append(items, group.Diagnostics...)
	}
	return items
}

func reportGroupNameByItemID(report *model.Report, id string) string {
	if report == nil {
		return model.ReportGroupContentQuality
	}
	for _, group := range report.Report {
		for _, item := range group.Diagnostics {
			if item.ID == id {
				return group.Name
			}
		}
	}
	return model.ReportGroupContentQuality
}

func (e Executor) evaluateSemanticReportsWithLLM(ctx context.Context, scanCtx *model.ScanContext, baseReports []model.ReportItem) ([]model.ReportItem, error) {
	if !e.SemanticLLM.Enabled() {
		return nil, nil
	}

	reports, err := evaluator.AnalyzeSemanticReportsWithLLM(ctx, evaluator.SemanticReportInput{
		Domain:       scanCtx.Domain,
		CompanyName:  scanCtx.Input.CompanyName,
		BaseReports:  baseReports,
		PageExtracts: scanCtx.PageExtracts,
		LLM:          e.SemanticLLM,
	})
	if err != nil {
		return nil, err
	}
	return reports, nil
}
