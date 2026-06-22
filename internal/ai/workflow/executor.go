package workflow

import (
	"AI_Visibility_Scanner/internal/checker"
	"context"
	"net/url"
	"time"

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

func (e Executor) Execute(ctx context.Context, scanCtx *model.ScanContext, plan Plan) error {
	// scanCtx 是整条流水线共享的上下文，步骤之间通过它传递结果。
	var site *url.URL
	completedSteps := make([]string, 0, len(plan.Steps)) // 报告里展示实际跑过哪些步骤。
	scanCtx.EnsureReport().UpdateScanInfo(scanCtx, completedSteps)

	for _, step := range plan.Steps {
		scanCtx.CurrentStep = step // 每轮推进前记录当前步骤，方便失败定位。
		switch step {
		case model.StepValidateURL:
			// 标准化 URL
			parsed, err := crawler.NormalizeWebsiteURL(scanCtx.Input.WebsiteURL)
			if err != nil {
				return e.fail(scanCtx, step, err)
			}
			// 防止 SSRF：所有外部请求先校验公网地址。
			if err := e.Fetcher.Guard.Validate(ctx, parsed); err != nil {
				return e.fail(scanCtx, step, err)
			}
			site = parsed                           // 后续 robots/sitemap/page 都基于规范化 URL。
			scanCtx.NormalizedURL = parsed.String() // 报告展示用。
			scanCtx.Domain = parsed.Hostname()      // 搜索收录和 LLM prompt 会用域名。

		case model.StepFetchRobots:
			// 抓取 robots.txt，并写入 AI crawler 协议诊断报告。
			scanCtx.Robots = crawler.FetchRobots(ctx, e.Fetcher, site)
			scanCtx.EnsureReport().UpsertStage(checker.AnalyzeAICrawlerProtocol(scanCtx.Robots))

		case model.StepFetchSitemap:
			// 抓取 sitemap，用于发现更多页面。
			scanCtx.Sitemap = crawler.FetchSitemap(ctx, e.Fetcher, site, scanCtx.Robots)

		case model.StepDiscoverPages:
			// 从首页和 sitemap 合并发现待扫描 URL。
			homepageURL := *site
			homepage := e.Fetcher.Fetch(ctx, &homepageURL)
			scanCtx.Homepage = homepage
			if homepage.Error != "" || homepage.StatusCode < 200 || homepage.StatusCode >= 400 {
				return e.failMessage(scanCtx, step, "首页不可读："+homepage.Error)
			}
			scanCtx.DiscoveredURLs = crawler.DiscoverPages(site, scanCtx.Sitemap.DiscoveredURLs, homepage.Body, scanCtx.Input.MaxPages)

		case model.StepFetchPages:
			// 抓取待分析页面。
			scanCtx.FetchedPages = e.fetchPages(ctx, scanCtx.DiscoveredURLs)

		case model.StepExtractPages:
			// 从 HTML 中抽取标题、正文、结构化数据等。
			scanCtx.PageExtracts = extractPages(scanCtx.FetchedPages)
			llmClient, llmConfigured := e.newLLMClient()
			scanCtx.WebSearchEnabled = llmConfigured
			scanCtx.EnsureReport().UpsertStage(checker.CrawlabilityReport(
				checker.AnalyzeSearchIndex(ctx, checker.SearchIndexInput{
					Domain:              scanCtx.Domain,
					WebSearch:           llmClient,
					WebSearchConfigured: llmConfigured,
				}),
				checker.AnalyzeRendering(scanCtx.PageExtracts),
			))

		case model.StepAnalyzeReadability:
			// AI 可读性：Schema、语义 HTML、TDK。
			tdkDiagnostic := checker.AnalyzeTDK(scanCtx.PageExtracts, scanCtx.Input.CompanyName)
			diagnostics := []model.ReportItem{
				checker.AnalyzeSchemaOrg(scanCtx.PageExtracts),
				checker.AnalyzeSemanticHTML(scanCtx.PageExtracts),
				model.ReportItemFromDiagnostic(tdkDiagnostic),
			}
			scanCtx.EnsureReport().UpsertStage(model.ReportStageItems{
				Name:        "AI 可读性与结构",
				Diagnostics: diagnostics,
			})

		case model.StepAnalyzeContentQuality:
			// 内容质量：QA 密度、品牌产品共现、内容中心。
			cooccurrenceDiagnostic := checker.AnalyzeBrandProductCooccurrence(scanCtx.PageExtracts, scanCtx.Input.CompanyName)
			diagnostics := []model.ReportItem{
				checker.AnalyzeQADensity(scanCtx.PageExtracts),
				model.ReportItemFromDiagnostic(cooccurrenceDiagnostic),
				checker.AnalyzeContentHub(scanCtx.PageExtracts, scanCtx.DiscoveredURLs),
			}
			scanCtx.EnsureReport().UpsertStage(model.ReportStageItems{
				Name:        "内容质量与实体相关性",
				Diagnostics: diagnostics,
			})

		case model.StepOptionalLLMEvaluation:
			// 只把 TDK 和品牌/产品共现这类语义判断交给 LLM。
			scanCtx.LLMEnabled = e.llmConfigured()
			updated, err := e.evaluateSemanticDiagnosticsWithLLM(ctx, scanCtx)
			if err != nil {
				return e.fail(scanCtx, step, err)
			}
			scanCtx.EnsureReport().RefreshDiagnostics(updated)

		case model.StepBuildReport:
			// 前面各诊断阶段已经写入报告，这里只补齐完成状态和时间。
			scanCtx.Status = model.ScanStatusCompleted
			scanCtx.CompletedAt = time.Now()
		}
		completedSteps = append(completedSteps, string(step))
		scanCtx.EnsureReport().UpdateScanInfo(scanCtx, completedSteps)
	}

	scanCtx.CurrentStep = model.StepCompleted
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

func (e Executor) evaluateSemanticDiagnosticsWithLLM(ctx context.Context, scanCtx *model.ScanContext) ([]model.DiagnosticResult, error) {
	// TDK 和共现率是语义判断项，必须等 LLM 返回后再继续生成报告。
	baseDiagnostics := []model.DiagnosticResult{
		checker.AnalyzeTDK(scanCtx.PageExtracts, scanCtx.Input.CompanyName),
		checker.AnalyzeBrandProductCooccurrence(scanCtx.PageExtracts, scanCtx.Input.CompanyName),
	}
	if !e.llmConfigured() {
		return baseDiagnostics, nil
	}

	client, _ := e.newLLMClient()
	diagnostics, err := evaluator.AnalyzeSemanticDiagnosticsWithLLM(ctx, evaluator.SemanticDiagnosticsInput{
		Domain:       scanCtx.Domain,
		CompanyName:  scanCtx.Input.CompanyName,
		Diagnostics:  baseDiagnostics,
		PageExtracts: scanCtx.PageExtracts,
		LLM:          client,
		LLMModel:     e.LLMModel,
	})
	if err != nil {
		return nil, err
	}
	return diagnostics, nil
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

func (e Executor) fail(scanCtx *model.ScanContext, step model.ScanStep, err error) error {
	// 将 error 转成统一失败状态。
	return e.failMessage(scanCtx, step, err.Error())
}

func (Executor) failMessage(scanCtx *model.ScanContext, step model.ScanStep, message string) error {
	// fatal 错误会中断扫描。
	scanCtx.Status = model.ScanStatusFailed
	scanCtx.CurrentStep = model.StepFailed
	scanCtx.CompletedAt = time.Now()
	scanCtx.Errors = append(scanCtx.Errors, model.ScanError{Step: step, Message: message, Fatal: true})
	scanCtx.EnsureReport().UpdateScanInfo(scanCtx, nil)
	return &ExecutionError{Step: step, Message: message}
}

type ExecutionError struct {
	Step    model.ScanStep
	Message string
}

func (e *ExecutionError) Error() string {
	return string(e.Step) + ": " + e.Message
}
