const state = {
  report: null,
  recentTargets: JSON.parse(localStorage.getItem("ai_visibility_recent_targets") || "[]"),
};

const els = {
  form: document.querySelector("#scanForm"),
  websiteUrl: document.querySelector("#websiteUrl"),
  companyName: document.querySelector("#companyName"),
  maxPages: document.querySelector("#maxPages"),
  apiBaseUrl: document.querySelector("#apiBaseUrl"),
  scanButton: document.querySelector("#scanButton"),
  healthButton: document.querySelector("#healthButton"),
  apiStatusDot: document.querySelector("#apiStatusDot"),
  apiStatusText: document.querySelector("#apiStatusText"),
  loadingStrip: document.querySelector("#loadingStrip"),
  errorBox: document.querySelector("#errorBox"),
  reportTitle: document.querySelector("#reportTitle"),
  reportSubtitle: document.querySelector("#reportSubtitle"),
  reportMeta: document.querySelector("#reportMeta"),
  overallScore: document.querySelector("#overallScore"),
  overallGrade: document.querySelector("#overallGrade"),
  scoreRing: document.querySelector("#scoreRing"),
  visibilityLevel: document.querySelector("#visibilityLevel"),
  oneSentence: document.querySelector("#oneSentence"),
  metricStrip: document.querySelector("#metricStrip"),
  strengthList: document.querySelector("#strengthList"),
  riskList: document.querySelector("#riskList"),
  strengthCount: document.querySelector("#strengthCount"),
  riskCount: document.querySelector("#riskCount"),
  technicalChecks: document.querySelector("#technicalChecks"),
  diagnosticList: document.querySelector("#diagnosticList"),
  diagnosticCount: document.querySelector("#diagnosticCount"),
  recommendationList: document.querySelector("#recommendationList"),
  recommendationCount: document.querySelector("#recommendationCount"),
  pageTableBody: document.querySelector("#pageTableBody"),
  pageCount: document.querySelector("#pageCount"),
  recentTargets: document.querySelector("#recentTargets"),
  recentCount: document.querySelector("#recentCount"),
};

renderRecentTargets();
checkHealth();

els.form.addEventListener("submit", async (event) => {
  event.preventDefault();
  await runScan();
});

els.healthButton.addEventListener("click", checkHealth);

document.querySelectorAll(".tab-button").forEach((button) => {
  button.addEventListener("click", () => {
    document.querySelectorAll(".tab-button").forEach((item) => item.classList.remove("is-active"));
    document.querySelectorAll(".tab-content").forEach((item) => item.classList.remove("is-active"));
    button.classList.add("is-active");
    document.querySelector(`#tab-${button.dataset.tab}`).classList.add("is-active");
  });
});

async function runScan() {
  const payload = {
    website_url: els.websiteUrl.value.trim(),
    company_name: els.companyName.value.trim(),
    max_pages: Number(els.maxPages.value || 10),
  };

  if (!payload.website_url) {
    showError("请输入待扫描官网地址。");
    return;
  }

  setLoading(true);
  hideError();

  try {
    const response = await fetch(`${apiBase()}/scan`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    const json = await response.json().catch(() => ({}));

    if (!response.ok) {
      throw new Error(json.message || `扫描失败：HTTP ${response.status}`);
    }

    const report = json?.data?.report || json?.data?.Report || json?.report;
    if (!report) {
      throw new Error("接口返回中没有 report 字段。");
    }

    state.report = report;
    rememberTarget(payload);
    renderReport(report);
    setApiStatus("online", "API 已连接");
  } catch (error) {
    showError(error.message || "扫描请求失败。");
    setApiStatus("error", "API 异常");
  } finally {
    setLoading(false);
  }
}

async function checkHealth() {
  setApiStatus("", "检查中...");
  try {
    const response = await fetch(`${apiBase()}/health`);
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }
    setApiStatus("online", "API 正常");
  } catch {
    setApiStatus("error", "API 未连接");
  }
}

function renderReport(report) {
  const summary = report.summary || {};
  const metadata = report.metadata || {};
  const diagnostics = report.diagnostics || [];
  const recommendations = report.recommendations || [];
  const pages = report.page_analysis || [];

  const score = clampNumber(summary.overall_score, 0, 100);
  els.reportTitle.textContent = report.website_url || "扫描报告";
  els.reportSubtitle.textContent = summary.one_sentence_diagnosis || "已生成结构化 AI 可见性报告。";
  els.reportMeta.innerHTML = `
    <strong>${formatDate(report.scanned_at)}</strong>
    <span>${metadata.pages_scanned || 0} pages · ${metadata.scan_duration_ms || 0} ms</span>
    <span>${metadata.llm_enabled ? "LLM enabled" : "LLM skipped"} · ${metadata.web_search_enabled ? "web-search enabled" : "web-search skipped"}</span>
  `;
  els.overallScore.textContent = Number.isFinite(score) ? score : "--";
  els.overallGrade.textContent = summary.grade || "Grade";
  els.scoreRing.style.setProperty("--score", Number.isFinite(score) ? score : 0);
  els.visibilityLevel.textContent = summary.ai_visibility_level || "AI 可见性水平";
  els.oneSentence.textContent = summary.one_sentence_diagnosis || "暂无一句话诊断。";

  renderScores(report.scores || {});
  renderList(els.strengthList, summary.top_strengths || [], "扫描完成后展示。");
  renderList(els.riskList, summary.top_risks || [], "扫描完成后展示。");
  els.strengthCount.textContent = String((summary.top_strengths || []).length);
  els.riskCount.textContent = String((summary.top_risks || []).length);

  renderTechnicalChecks(report.technical_checks || {});
  renderDiagnostics(diagnostics);
  renderRecommendations(recommendations);
  renderPages(pages);
}

function renderScores(scores) {
  const items = [
    ["AI Crawlability", scores.ai_crawlability || scores.crawlability],
    ["AI Readability", scores.ai_readability || scores.readability],
    ["Content Quality", scores.content_quality || scores.content],
  ];

  els.metricStrip.innerHTML = items
    .map(([label, value]) => {
      const rawScore = value?.score;
      const score = rawScore ?? "--";
      const width = Number.isFinite(Number(rawScore)) ? clampNumber(rawScore, 0, 100) : 0;
      const level = value?.level || "pending";
      const weight = value?.weight ? `权重 ${value.weight}` : "等待评分";
      return `
        <article style="--metric-score: ${width}%">
          <span>${escapeHtml(label)}</span>
          <strong>${escapeHtml(String(score))}</strong>
          <p>${escapeHtml(level)} · ${escapeHtml(weight)}</p>
        </article>
      `;
    })
    .join("");
}

function renderTechnicalChecks(checks) {
  const robots = checks.robots_txt || {};
  const sitemap = checks.sitemap_xml || {};
  const search = checks.search_index || {};
  const rendering = checks.rendering || {};

  const rows = [
    ["Robots", robots.exists ? "存在" : "缺失", robots.allows_general_crawling ? "允许通用抓取" : robots.error || "未确认"],
    ["Sitemap", sitemap.exists ? "存在" : "缺失", `${(sitemap.discovered_urls || []).length} 个 URL`],
    ["Search Index", boolText(search.indexed), search.summary || search.query || "未启用或未返回"],
    ["Rendering", rendering.render_mode || rendering.mode || "--", rendering.summary || "CSR / SSR 静态信号"],
  ];

  els.technicalChecks.innerHTML = rows
    .map(
      ([label, value, desc]) => `
        <article>
          <span>${escapeHtml(label)}</span>
          <strong>${escapeHtml(String(value || "--"))}</strong>
          <p>${escapeHtml(String(desc || ""))}</p>
        </article>
      `,
    )
    .join("");
}

function renderDiagnostics(diagnostics) {
  els.diagnosticCount.textContent = String(diagnostics.length);
  if (!diagnostics.length) {
    els.diagnosticList.innerHTML = `<div class="empty-state">暂无诊断数据</div>`;
    return;
  }

  els.diagnosticList.innerHTML = diagnostics
    .map((item) => {
      const score = item.score == null ? "" : `<span class="small-chip">score ${item.score}</span>`;
      return `
        <article class="diagnostic-item">
          <div class="diagnostic-head">
            <h3>${escapeHtml(item.title || item.id || "诊断项")}</h3>
            <span class="status-chip ${escapeHtml(item.status || "skipped")}">${escapeHtml(item.status || "skipped")}</span>
          </div>
          <p>${escapeHtml(item.description || "暂无说明。")}</p>
          <div class="badge-row">
            <span class="small-chip">${escapeHtml(item.category || "unknown")}</span>
            <span class="small-chip">${escapeHtml(item.severity || "info")}</span>
            ${score}
          </div>
        </article>
      `;
    })
    .join("");
}

function renderRecommendations(recommendations) {
  els.recommendationCount.textContent = String(recommendations.length);
  if (!recommendations.length) {
    els.recommendationList.innerHTML = `<div class="empty-state">暂无建议数据</div>`;
    return;
  }

  els.recommendationList.innerHTML = recommendations
    .map(
      (item) => `
        <article class="recommendation-item">
          <div class="recommendation-head">
            <h3>${escapeHtml(item.title || "优化建议")}</h3>
            <span class="priority-chip">P${escapeHtml(String(item.priority || "-"))}</span>
          </div>
          <p>${escapeHtml(item.description || "暂无说明。")}</p>
          <div class="badge-row">
            <span class="small-chip">Impact: ${escapeHtml(item.impact || "--")}</span>
            <span class="small-chip">Effort: ${escapeHtml(item.effort || "--")}</span>
          </div>
        </article>
      `,
    )
    .join("");
}

function renderPages(pages) {
  els.pageCount.textContent = String(pages.length);
  if (!pages.length) {
    els.pageTableBody.innerHTML = `<tr><td colspan="5">暂无页面数据</td></tr>`;
    return;
  }

  els.pageTableBody.innerHTML = pages
    .map(
      (page) => `
        <tr>
          <td class="url-cell" title="${escapeHtml(page.url || "")}">${escapeHtml(page.url || "--")}</td>
          <td>${escapeHtml(String(page.status_code || "--"))}</td>
          <td>${escapeHtml(page.render_mode || "--")}</td>
          <td>${escapeHtml(String(page.word_count || 0))}</td>
          <td>${escapeHtml((page.structured_data_types || []).join(", ") || "--")}</td>
        </tr>
      `,
    )
    .join("");
}

function rememberTarget(payload) {
  const item = {
    website_url: payload.website_url,
    company_name: payload.company_name,
    max_pages: payload.max_pages,
  };
  state.recentTargets = [
    item,
    ...state.recentTargets.filter((target) => target.website_url !== item.website_url),
  ].slice(0, 5);
  localStorage.setItem("ai_visibility_recent_targets", JSON.stringify(state.recentTargets));
  renderRecentTargets();
}

function renderRecentTargets() {
  els.recentCount.textContent = String(state.recentTargets.length);
  if (!state.recentTargets.length) {
    els.recentTargets.innerHTML = `<div class="empty-mini">暂无扫描记录</div>`;
    return;
  }

  els.recentTargets.innerHTML = state.recentTargets
    .map(
      (item, index) => `
        <button class="recent-target" type="button" data-index="${index}">
          <strong>${escapeHtml(item.company_name || hostname(item.website_url) || "未命名")}</strong>
          <span>${escapeHtml(hostname(item.website_url) || item.website_url)}</span>
        </button>
      `,
    )
    .join("");

  els.recentTargets.querySelectorAll(".recent-target").forEach((button) => {
    button.addEventListener("click", () => {
      const item = state.recentTargets[Number(button.dataset.index)];
      els.websiteUrl.value = item.website_url || "";
      els.companyName.value = item.company_name || "";
      els.maxPages.value = item.max_pages || 10;
    });
  });
}

function renderList(element, items, emptyText) {
  if (!items.length) {
    element.innerHTML = `<li>${escapeHtml(emptyText)}</li>`;
    return;
  }
  element.innerHTML = items.map((item) => `<li>${escapeHtml(item)}</li>`).join("");
}

function setLoading(isLoading) {
  els.scanButton.disabled = isLoading;
  els.loadingStrip.hidden = !isLoading;
  els.scanButton.innerHTML = isLoading
    ? `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3a9 9 0 1 0 9 9"/></svg>扫描中...`
    : `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M11 4a7 7 0 1 0 4.95 11.95L20 20"/><path d="M11 8v3.2l2.2 1.3"/></svg>开始扫描`;
}

function showError(message) {
  els.errorBox.hidden = false;
  els.errorBox.textContent = message;
}

function hideError() {
  els.errorBox.hidden = true;
  els.errorBox.textContent = "";
}

function setApiStatus(status, text) {
  els.apiStatusDot.className = `status-dot ${status ? `is-${status}` : ""}`;
  els.apiStatusText.textContent = text;
}

function apiBase() {
  return els.apiBaseUrl.value.trim().replace(/\/$/, "") || "http://localhost:8080/api";
}

function hostname(raw) {
  try {
    const withScheme = raw.includes("://") ? raw : `https://${raw}`;
    return new URL(withScheme).hostname;
  } catch {
    return "";
  }
}

function formatDate(value) {
  if (!value) return "暂无时间";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "暂无时间";
  return date.toLocaleString("zh-CN", { hour12: false });
}

function boolText(value) {
  if (value === true) return "已观察到";
  if (value === false) return "未观察到";
  return "--";
}

function clampNumber(value, min, max) {
  const number = Number(value);
  if (!Number.isFinite(number)) return NaN;
  return Math.max(min, Math.min(max, number));
}

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}
