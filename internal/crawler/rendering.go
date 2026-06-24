package crawler

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"AI_Visibility_Scanner/internal/model"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

const defaultRenderTimeout = 40 * time.Second

func CompareRendering(ctx context.Context, guard SSRFGuard, target *url.URL, userAgent string) model.RenderingComparison {
	// chromedp分别抓取 JS 开启/禁用后的 DOM，用于判断纯 CSR 风险。
	result := model.RenderingComparison{}
	if target == nil {
		result.Error = "URL 为空"
		return result
	}
	result.URL = target.String()

	enabled, err := renderSnapshot(ctx, guard, target, userAgent, false)
	if err != nil {
		result.Error = fmt.Sprintf("JS 开启渲染抓取失败：%v", err)
		result.JSEnabled = enabled
		return result
	}
	result.JSEnabled = enabled

	disabled, err := renderSnapshot(ctx, guard, target, userAgent, true)
	if err != nil {
		result.Error = fmt.Sprintf("JS 禁用渲染抓取失败：%v", err)
		result.JSDisabled = disabled
		return result
	}
	result.JSDisabled = disabled
	// 保留率越低，说明页面内容越依赖 JS 注入；不执行 JS 的 crawler 看到的正文越少。
	result.HTMLRetentionRatio = ratio(disabled.HTMLBytes, enabled.HTMLBytes)
	result.TextRetentionRatio = ratio(disabled.TextBytes, enabled.TextBytes)
	return result
}

func renderSnapshot(ctx context.Context, guard SSRFGuard, target *url.URL, userAgent string, disableJS bool) (model.RenderingSnapshot, error) {
	snapshot := model.RenderingSnapshot{URL: target.String()}
	if err := guard.Validate(ctx, target); err != nil {
		snapshot.Error = err.Error()
		return snapshot, err
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, defaultRenderTimeout)
	defer cancel()

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Headless,
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.DisableGPU,
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-sync", true),
		chromedp.UserAgent(userAgent),
	)
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(timeoutCtx, opts...)
	defer cancelAlloc()

	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()

	// 浏览器会请求页面里的图片、脚本、接口等子资源；逐个校验，避免页面诱导访问内网地址。
	chromedp.ListenTarget(browserCtx, func(event any) {
		request, ok := event.(*fetch.EventRequestPaused)
		if !ok || request.Request == nil {
			return
		}
		go handlePausedRequest(browserCtx, guard, request)
	})

	var html string
	var finalURL string
	tasks := chromedp.Tasks{
		// 开启请求拦截后，每个浏览器网络请求都会先进入 handlePausedRequest 做 SSRF 校验。
		fetch.Enable().WithPatterns([]*fetch.RequestPattern{{URLPattern: "*", RequestStage: fetch.RequestStageRequest}}),
		// 同一套流程分别跑 JS 开启和禁用，用差值判断页面是否过度依赖客户端渲染。
		emulation.SetScriptExecutionDisabled(disableJS),
		navigateWithoutLoadWait(target.String()),
		chromedp.WaitReady("html", chromedp.ByQuery),
		// 给 CSR 页面一个短暂执行窗口；时间过长会让慢接口影响整体扫描耗时。
		chromedp.Sleep(3 * time.Second),
		chromedp.OuterHTML("html", &html, chromedp.ByQuery),
		chromedp.Location(&finalURL),
	}
	if err := chromedp.Run(browserCtx, tasks); err != nil {
		snapshot.Error = err.Error()
		return snapshot, err
	}

	snapshot.FinalURL = finalURL
	snapshot.HTML = html
	snapshot.HTMLBytes = len([]byte(html))
	plainText := visibleText(html)
	snapshot.TextBytes = len([]byte(plainText))
	snapshot.WordCount = countWords(plainText)
	return snapshot, nil
}

func navigateWithoutLoadWait(rawURL string) chromedp.Action {
	// page.Navigate 只发起导航，不等待整页 load，避免被慢资源或长连接拖到超时。
	return chromedp.ActionFunc(func(ctx context.Context) error {
		_, _, errorText, _, err := page.Navigate(rawURL).Do(ctx)
		if err != nil {
			return err
		}
		if errorText != "" {
			return fmt.Errorf("page load error %s", errorText)
		}
		return nil
	})
}

func handlePausedRequest(ctx context.Context, guard SSRFGuard, event *fetch.EventRequestPaused) {
	rawURL := event.Request.URL
	parsed, err := url.Parse(rawURL)
	if err != nil {
		_ = chromedp.Run(ctx, fetch.FailRequest(event.RequestID, network.ErrorReasonBlockedByClient))
		return
	}

	if parsed.Scheme == "http" || parsed.Scheme == "https" {
		// 子资源也必须通过 SSRF 防护，不能只校验入口 URL。
		if err := guard.Validate(ctx, parsed); err != nil {
			_ = chromedp.Run(ctx, fetch.FailRequest(event.RequestID, network.ErrorReasonBlockedByClient))
			return
		}
	} else if !allowedBrowserInternalScheme(parsed.Scheme) {
		_ = chromedp.Run(ctx, fetch.FailRequest(event.RequestID, network.ErrorReasonBlockedByClient))
		return
	}

	_ = chromedp.Run(ctx, fetch.ContinueRequest(event.RequestID))
}

func allowedBrowserInternalScheme(scheme string) bool {
	switch strings.ToLower(scheme) {
	case "about", "data", "blob":
		return true
	default:
		return false
	}
}

func ratio(part int, total int) float64 {
	if total <= 0 {
		return 0
	}
	return float64(part) / float64(total)
}
