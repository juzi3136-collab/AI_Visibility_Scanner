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
	// 使用真实浏览器分别抓取 JS 开启/禁用后的 DOM，用于判断纯 CSR 风险。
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
		fetch.Enable().WithPatterns([]*fetch.RequestPattern{{URLPattern: "*", RequestStage: fetch.RequestStageRequest}}),
		emulation.SetScriptExecutionDisabled(disableJS),
		navigateWithoutLoadWait(target.String()),
		chromedp.WaitReady("html", chromedp.ByQuery),
		chromedp.Sleep(2 * time.Second),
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
