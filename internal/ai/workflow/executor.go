package workflow

import (
	"context"
	"net/url"
	"time"

	"AI_Visibility_Scanner/internal/checker"
	"AI_Visibility_Scanner/internal/crawler"
	"AI_Visibility_Scanner/internal/evaluator"
	"AI_Visibility_Scanner/internal/model"
	"AI_Visibility_Scanner/internal/report"
)

type Executor struct {
	Fetcher    *crawler.Fetcher // HTTP 抓取器
	LLMAPIKey  string           // LLM API 密钥
	LLMBaseURL string           // LLM 基础地址
	LLMEnabled bool             // 是否启用 LLM
	LLMModel   string           // LLM 模型名
}

func NewExecutor() Executor {
	return Executor{Fetcher: crawler.NewFetcher()}
}

func (e Executor) Execute(ctx context.Context, scanCtx *model.ScanContext, plan Plan) error {
	// scanCtx 是整条流水线共享的上下文，步骤之间通过它传递结果。
	var site *url.URL
	completedSteps := make([]string, 0, len(plan.Steps))

	for _, step := range plan.Steps {
		scanCtx.CurrentStep = step
		switch step {
		case model.StepValidateURL:
			// 标准化 URL
			parsed, err := crawler.NormalizeWebsiteURL(scanCtx.Input.WebsiteURL)
			if err != nil {
				return e.fail(scanCtx, step, err)
			}
			//防止ssrf
			if err := e.Fetcher.Guard.Validate(ctx, parsed); err != nil {
				return e.fail(scanCtx, step, err)
			}
			site = parsed
			scanCtx.NormalizedURL = parsed.String()
			scanCtx.Domain = parsed.Hostname()

		case model.StepFetchRobots:
			// 抓取 robots.txt，判断 crawler 访问策略。
			scanCtx.Robots = crawler.FetchRobots(ctx, e.Fetcher, site)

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

		case model.StepAnalyzeCrawlability:
			// 可抓取性：robots、搜索收录、渲染方式。
			llmClient, llmConfigured := e.newLLMClient()
			scanCtx.Diagnostics = append(scanCtx.Diagnostics,
				checker.AnalyzeAICrawlerProtocol(scanCtx.Robots),
				checker.AnalyzeSearchIndex(ctx, checker.SearchIndexInput{
					Domain:              scanCtx.Domain,
					WebSearch:           llmClient,
					WebSearchConfigured: llmConfigured,
				}),
				checker.AnalyzeRendering(scanCtx.PageExtracts),
			)

		case model.StepAnalyzeReadability:
			// AI 可读性：Schema、语义 HTML、TDK。
			scanCtx.Diagnostics = append(scanCtx.Diagnostics,
				checker.AnalyzeSchemaOrg(scanCtx.PageExtracts),
				checker.AnalyzeSemanticHTML(scanCtx.PageExtracts),
				checker.AnalyzeTDK(scanCtx.PageExtracts, scanCtx.Input.CompanyName),
			)

		case model.StepAnalyzeContentQuality:
			// 内容质量：QA 密度、品牌产品共现、内容中心。
			scanCtx.Diagnostics = append(scanCtx.Diagnostics,
				checker.AnalyzeQADensity(scanCtx.PageExtracts),
				checker.AnalyzeBrandProductCooccurrence(scanCtx.PageExtracts, scanCtx.Input.CompanyName),
				checker.AnalyzeContentHub(scanCtx.PageExtracts, scanCtx.DiscoveredURLs),
			)

		case model.StepOptionalLLMEvaluation:
			// 把全部诊断和结构化页面结果注入 prompt，由 LLM 生成综合审计 JSON。
			scanCtx.LLMEnabled = e.LLMEnabled
			e.evaluateVisibilityWithLLM(ctx, scanCtx)

		case model.StepScoring:
			// 优先使用 LLM 基于结构化诊断结果给出的维度评分；没有 LLM 时维度保持 pending。
			scanCtx.WebSearchEnabled = e.llmConfigured()
			if scores, ok := evaluator.DimensionScoresFromLLM(scanCtx.Diagnostics); ok {
				scanCtx.DimensionScores = scores
			} else {
				scanCtx.DimensionScores = evaluator.PendingDimensionScores()
			}

		case model.StepBuildReport:
			// 汇总上下文，生成最终报告。
			scanCtx.Status = model.ScanStatusCompleted
			scanCtx.CompletedAt = time.Now()
			built := report.Build(scanCtx, completedSteps)
			scanCtx.Report = &built
		}
		completedSteps = append(completedSteps, string(step))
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
		page := e.Fetcher.Fetch(ctx, parsed)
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

func (e Executor) evaluateVisibilityWithLLM(ctx context.Context, scanCtx *model.ScanContext) {
	// LLM 未配置时保留 skipped 诊断，不影响结构化扫描结果。
	if !e.llmConfigured() {
		scanCtx.Diagnostics = append(scanCtx.Diagnostics, model.DiagnosticResult{
			ID:       "llm_ai_visibility_audit",
			Category: model.CategoryLLMVisibilityAudit,
			Title:    "LLM 综合可见性审计",
			Status:   model.DiagnosticSkipped,
			Severity: "info",
			Data: map[string]any{
				"enabled": false,
				"reason":  "llm_config_incomplete",
			},
		})
		return
	}

	client, _ := e.newLLMClient()
	// 将全部扫描上下文和结构化诊断结果转换为 structured_results 并发给 LLM。
	diagnostic, err := evaluator.AnalyzeVisibilityWithLLM(ctx, evaluator.LLMVisibilityAuditInput{
		Domain:         scanCtx.Domain,
		CompanyName:    scanCtx.Input.CompanyName,
		Robots:         scanCtx.Robots,
		Sitemap:        scanCtx.Sitemap,
		DiscoveredURLs: scanCtx.DiscoveredURLs,
		FetchedPages:   scanCtx.FetchedPages,
		PageExtracts:   scanCtx.PageExtracts,
		Diagnostics:    scanCtx.Diagnostics,
		LLM:            client,
		LLMModel:       e.LLMModel,
	})
	if err != nil {
		scanCtx.Diagnostics = append(scanCtx.Diagnostics, model.DiagnosticResult{
			ID:       "llm_ai_visibility_audit",
			Category: model.CategoryLLMVisibilityAudit,
			Title:    "LLM 综合可见性审计",
			Status:   model.DiagnosticSkipped,
			Severity: "info",
			Data: map[string]any{
				"enabled": true,
				"model":   e.LLMModel,
				"error":   err.Error(),
			},
		})
		scanCtx.Errors = append(scanCtx.Errors, model.ScanError{Step: model.StepOptionalLLMEvaluation, Message: err.Error(), Fatal: false})
		return
	}

	scanCtx.Diagnostics = append(scanCtx.Diagnostics, diagnostic)
}

func (e Executor) newLLMClient() (evaluator.Client, bool) {
	if !e.llmConfigured() {
		return evaluator.Client{}, false
	}
	return evaluator.NewClient(evaluator.ClientOptions{
		APIKey:  e.LLMAPIKey,
		BaseURL: e.LLMBaseURL,
		Model:   e.LLMModel,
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
	return &ExecutionError{Step: step, Message: message}
}

type ExecutionError struct {
	Step    model.ScanStep
	Message string
}

func (e *ExecutionError) Error() string {
	return string(e.Step) + ": " + e.Message
}
