import "./styles.css";
import { overviewView } from "./views/overview-view";
import { samplesView } from "./views/samples-view";
import { batchesView } from "./views/batches-view";
import { observationsView } from "./views/observations-view";
import { diffractionView } from "./views/diffraction-view";
import { reviewsView } from "./views/reviews-view";

type Sample = {
  id: string; name: string; construct_id: string; buffer: string; purity: number;
  aggregation: number; concentration: number; stability_score: number; status: string; gate_reason: string;
};
type Batch = {
  id: string; sample_id: string; status: string; candidate_count: number;
  condition_set: { version: number; conditions: Condition[] };
};
type Condition = {
  id: string; label: string; ph: number; precipitant: string; precipitant_percent: number;
  salt: string; salt_molar: number; temperature: number;
};
type Observation = {
  id: string; batch_id: string; condition_id: string; crystal_count: number; size_micron: number;
  integrity: number; birefringence: number; confidence: number; morphology: string; status: string; reason: string;
};
type Assessment = {
  id: string; diffraction_id: string; score: number; status: string;
  passed_rules: string[]; failed_rules: string[]; next_action: string;
};
type Recommendation = {
  id: string; source_id: string; reason: string; protectant_plan: string; decision: string; reviewer?: string;
};
type Dashboard = {
  sample_total: number; eligible_samples: number; blocked_samples: number; batch_total: number;
  observation_total: number; candidate_observations: number; review_total: number;
  diffraction_total: number; candidate_assessments: number; recent_events: Event[];
};
type Event = { id: string; type: string; message: string; actor: string; created_at: string };

const apiBase = "/v1";
const apiPaths = {
  samples: "/v1/samples",
  batches: "/v1/batches",
  observations: "/v1/observations",
  diffraction: "/v1/diffraction",
  diffractions: "/v1/diffractions",
  assessments: "/v1/assessments",
  recommendations: "/v1/recommendations",
  reviews: "/v1/reviews",
  dashboard: "/v1/dashboard",
};
const state = {
  page: "overview",
  samples: [] as Sample[],
  batches: [] as Batch[],
  observations: [] as Observation[],
  assessments: [] as Assessment[],
  recommendations: [] as Recommendation[],
  dashboard: null as Dashboard | null,
  loading: false,
  notice: "",
};

const app = document.querySelector<HTMLDivElement>("#app")!;

function escapeHTML(value: unknown): string {
  return String(value ?? "")
    .replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;").replaceAll("'", "&#039;");
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${apiBase}${path}`, {
    headers: { "Content-Type": "application/json", ...(options?.headers ?? {}) }, ...options,
  });
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(payload.error?.message ?? "接口请求失败");
  return payload as T;
}

function route(path: string): string {
  return path.startsWith(apiBase) ? path.slice(apiBase.length) : path;
}

async function refresh(): Promise<void> {
  state.loading = true;
  render();
  try {
    const [dashboard, samples, batches, observations, assessments, recommendations] = await Promise.all([
      request<Dashboard>(route(apiPaths.dashboard)),
      request<{ items: Sample[] }>(route(apiPaths.samples)),
      request<{ items: Batch[] }>(route(apiPaths.batches)),
      request<{ items: Observation[] }>(route(apiPaths.observations)),
      request<{ items: Assessment[] }>(route(apiPaths.assessments)),
      request<{ items: Recommendation[] }>(route(apiPaths.recommendations)),
    ]);
    state.dashboard = dashboard;
    state.samples = samples.items;
    state.batches = batches.items;
    state.observations = observations.items;
    state.assessments = assessments.items;
    state.recommendations = recommendations.items;
  } catch (error) {
    state.notice = error instanceof Error ? error.message : "无法读取实验台数据";
  } finally {
    state.loading = false;
    render();
  }
}

function statusLabel(status: string): string {
  const labels: Record<string, string> = {
    eligible: "可筛选", blocked: "已阻断", pending: "待处理", running: "运行中",
    observing: "观察中", review: "待复核", candidate: "候选", rejected: "退回优化",
    rescreen: "建议复筛", negative: "未命中", approved: "已批准", returned: "已退回",
  };
  return labels[status] ?? status;
}

function badge(status: string): string {
  return `<span class="badge badge-${escapeHTML(status)}">${escapeHTML(statusLabel(status))}</span>`;
}

function render(): void {
  const dashboard = state.dashboard;
  app.innerHTML = `
    <div class="shell">
      <aside class="sidebar">
        <div class="brand"><span class="brand-mark">◎</span><div><strong>Crystal Atlas</strong><small>结构生物学实验台</small></div></div>
        <div class="workspace"><span class="eyebrow">CURRENT WORKSPACE</span><strong>蛋白构建体 · PXR-17</strong><span>实验批次 2026-08-A</span></div>
        <nav>${navItem("overview", "实验总览", "⌂")}${navItem("samples", "样品质量门禁", "◈")}${navItem("batches", "结晶条件矩阵", "▦")}${navItem("observations", "晶体观察", "✦")}${navItem("diffraction", "衍射质量", "◌")}${navItem("reviews", "复筛与复核", "✓")}</nav>
        <div class="sidebar-footer"><span class="pulse"></span> 规则引擎在线 <small>模拟阈值配置 v1.0</small></div>
      </aside>
      <main class="main">
        <header class="topbar"><div><span class="eyebrow">PROTEIN CRYSTAL OPERATIONS</span><h1>${pageTitle()}</h1></div><div class="top-actions"><span class="sync">${state.loading ? "同步中..." : "数据已同步"} <i></i></span><button class="ghost" id="refresh">刷新数据</button></div></header>
        ${state.notice ? `<div class="notice">${escapeHTML(state.notice)}<button id="clear-notice">关闭</button></div>` : ""}
        ${state.loading ? `<div class="loading">正在读取实验记录...</div>` : pageContent(dashboard)}
      </main>
    </div>`;
  bindEvents();
}

function navItem(page: string, label: string, icon: string): string {
  return `<button class="nav-item ${state.page === page ? "active" : ""}" data-page="${page}"><span>${icon}</span>${label}${page === "reviews" && state.recommendations.some(item => item.decision === "pending") ? `<b>${state.recommendations.filter(item => item.decision === "pending").length}</b>` : ""}</button>`;
}

function pageTitle(): string {
  const titles: Record<string, string> = {
    overview: "实验总览", samples: "样品质量门禁", batches: "结晶条件矩阵",
    observations: "晶体观察记录", diffraction: "衍射质量评估", reviews: "复筛与独立复核",
  };
  return titles[state.page] ?? "实验总览";
}

function pageContent(dashboard: Dashboard | null): string {
  if (state.page === "samples") return samplesView(samplesPage());
  if (state.page === "batches") return batchesView(batchesPage());
  if (state.page === "observations") return observationsView(observationsPage());
  if (state.page === "diffraction") return diffractionView(diffractionPage());
  if (state.page === "reviews") return reviewsView(reviewsPage());
  return overviewView(overviewPage(dashboard));
}

function overviewPage(dashboard: Dashboard | null): string {
  const cards = [
    ["样品总数", dashboard?.sample_total ?? 0, "已登记质量证据", "teal"],
    ["可进入筛选", dashboard?.eligible_samples ?? 0, "通过纯度与聚集门禁", "mint"],
    ["晶体候选", dashboard?.candidate_observations ?? 0, "可继续衍射评估", "amber"],
    ["待独立复核", dashboard?.review_total ?? 0, "低置信度观察", "rose"],
  ];
  return `<section class="hero"><div><span class="eyebrow">DECISION SURFACE / 01</span><h2>把每一颗晶体的证据<br/><em>串成可解释的下一步。</em></h2><p>从样品质量到衍射数据，实验台把专业阈值变成实验员可以立即执行的动作。</p></div><div class="hero-orbit"><div class="orbit-ring ring-one"></div><div class="orbit-ring ring-two"></div><span class="orbit-dot dot-one"></span><span class="orbit-dot dot-two"></span><span class="orbit-center">PXR<br/><small>17</small></span></div></section>
    <div class="metric-grid">${cards.map(([label, value, hint, tone]) => `<article class="metric-card ${tone}"><span>${label}</span><strong>${value}</strong><small>${hint}</small></article>`).join("")}</div>
    <div class="split-grid"><section class="panel"><div class="panel-heading"><div><span class="eyebrow">RECENT TRACE</span><h3>最近实验事件</h3></div><button class="text-button" data-page="reviews">查看复核 →</button></div>${eventsTable(dashboard?.recent_events ?? [])}</section><section class="panel signal-panel"><span class="eyebrow">QUALITY SIGNAL</span><h3>当前流程健康度</h3><div class="quality-score"><strong>${qualityScore(dashboard)}</strong><span>/ 100</span></div><div class="progress"><i style="width:${qualityScore(dashboard)}%"></i></div><p>质量信号综合样品门禁、观察命中和衍射候选状态，不替代实验员判断。</p><div class="signal-list"><span><i class="dot teal"></i>样品门禁 <b>${dashboard?.eligible_samples ?? 0}/${dashboard?.sample_total ?? 0}</b></span><span><i class="dot amber"></i>条件批次 <b>${dashboard?.batch_total ?? 0}</b></span><span><i class="dot rose"></i>复核队列 <b>${dashboard?.review_total ?? 0}</b></span></div></section></div>`;
}

function qualityScore(dashboard: Dashboard | null): number {
  if (!dashboard || dashboard.sample_total === 0) return 0;
  const gate = dashboard.eligible_samples / dashboard.sample_total;
  const crystals = dashboard.observation_total ? dashboard.candidate_observations / dashboard.observation_total : 0;
  const diffraction = dashboard.diffraction_total ? dashboard.candidate_assessments / dashboard.diffraction_total : 0;
  return Math.round((gate * 0.35 + crystals * 0.35 + diffraction * 0.3) * 100);
}

function eventsTable(events: Event[]): string {
  if (!events.length) return `<div class="empty"><span>○</span><strong>还没有实验事件</strong><small>从样品登记开始建立第一条证据链</small></div>`;
  return `<div class="event-list">${events.slice(0, 6).map(event => `<div class="event"><span class="event-icon">${event.type.includes("review") ? "!" : "·"}</span><div><strong>${event.message}</strong><small>${event.actor} · ${formatDate(event.created_at)}</small></div></div>`).join("")}</div>`;
}

function samplesPage(): string {
  return `<div class="page-grid"><section class="panel form-panel"><div class="panel-heading"><div><span class="eyebrow">QUALITY GATE</span><h3>登记蛋白样品</h3></div><span class="rule-chip">纯度 ≥ 92% · 聚集 ≤ 8%</span></div><form id="sample-form"><label>样品名称<input name="name" required placeholder="例如 PXR-17 / batch-03"/></label><label>缓冲液<input name="buffer" placeholder="20 mM HEPES, pH 7.5"/></label><div class="two-col"><label>纯度 (%)<input name="purity" type="number" value="96" min="0" max="100" step="0.1"/></label><label>聚集风险 (%)<input name="aggregation" type="number" value="3" min="0" max="100" step="0.1"/></label></div><div class="two-col"><label>浓度 (mg/mL)<input name="concentration" type="number" value="8" min="0.1" step="0.1"/></label><label>稳定性评分<input name="stability_score" type="number" value="0.82" min="0" max="1" step="0.01"/></label></div><button class="primary" type="submit">执行质量门禁 <span>→</span></button></form></section><section class="panel"><div class="panel-heading"><div><span class="eyebrow">SAMPLE REGISTER</span><h3>已登记样品</h3></div><span class="count">${state.samples.length} 条</span></div>${state.samples.length ? `<div class="sample-list">${state.samples.map(sample => `<article class="sample-row"><div class="sample-avatar">${escapeHTML(sample.name.slice(0, 2).toUpperCase())}</div><div class="sample-main"><strong>${escapeHTML(sample.name)}</strong><small>${escapeHTML(sample.buffer || "未填写缓冲液")} · ${sample.concentration} mg/mL</small></div><div class="sample-evidence"><span>纯度 <b>${sample.purity}%</b></span><span>聚集 <b>${sample.aggregation}%</b></span></div>${badge(sample.status)}</article>`).join("")}</div>` : `<div class="empty"><span>◈</span><strong>等待第一份样品</strong><small>提交后会立即执行门禁并回读状态</small></div>`}</section></div>`;
}

function batchesPage(): string {
  const eligible = state.samples.filter(sample => sample.status === "eligible");
  return `<div class="page-grid"><section class="panel form-panel"><div class="panel-heading"><div><span class="eyebrow">SCREEN MATRIX</span><h3>启动结晶筛选</h3></div><span class="rule-chip">版本自动递增</span></div>${eligible.length ? `<form id="batch-form"><label>选择样品<select name="sample_id">${eligible.map(sample => `<option value="${sample.id}">${escapeHTML(sample.name)}</option>`).join("")}</select></label><label>矩阵名称<input name="base_label" value="PEG 优化矩阵"/></label><div class="two-col"><label>pH 梯度<input name="ph_values" value="6.5,7.0,7.5"/></label><label>沉淀剂<input name="precipitant" value="PEG 3350"/></label></div><div class="two-col"><label>沉淀剂 (%)<input name="precipitant_values" value="16,20,24"/></label><label>盐与浓度<input name="salt" value="NaCl"/><input name="salt_molar" type="number" value="0.2" step="0.05"/></label></div><div class="two-col"><label>温度 (°C)<input name="temperature" type="number" value="18"/></label><label>添加剂<input name="additive" value="glycerol 2%"/></label></div><button class="primary" type="submit">生成条件矩阵 <span>→</span></button></form>` : `<div class="empty"><span>◈</span><strong>还没有可用样品</strong><small>先在样品质量门禁中提交一份合格样品</small></div>`}</section><section class="panel"><div class="panel-heading"><div><span class="eyebrow">BATCH HISTORY</span><h3>筛选批次</h3></div><span class="count">${state.batches.length} 个版本</span></div>${state.batches.length ? `<div class="batch-list">${state.batches.map(batch => `<article class="batch-card"><div class="batch-top"><div><strong>批次 ${escapeHTML(batch.id.slice(-8))}</strong><small>条件版本 v${batch.condition_set.version} · ${batch.condition_set.conditions.length} 个点</small></div>${badge(batch.status)}</div><div class="matrix-preview">${batch.condition_set.conditions.slice(0, 6).map(condition => `<span title="${escapeHTML(condition.label)}">pH ${condition.ph.toFixed(1)}<b>${condition.precipitant_percent}%</b></span>`).join("")}</div><footer><span>晶体候选 <b>${batch.candidate_count}</b></span><span>样品 ${escapeHTML(batch.sample_id.slice(-8))}</span></footer></article>`).join("")}</div>` : `<div class="empty"><span>▦</span><strong>尚未启动筛选批次</strong><small>从一个通过门禁的样品开始</small></div>`}</section></div>`;
}

function observationsPage(): string {
  const conditions = state.batches.flatMap(batch => batch.condition_set.conditions.map(condition => ({ ...condition, batchId: batch.id })));
  return `<div class="page-grid"><section class="panel form-panel"><div class="panel-heading"><div><span class="eyebrow">MORPHOLOGY LOG</span><h3>记录晶体观察</h3></div><span class="rule-chip">低置信度将复核</span></div>${conditions.length ? `<form id="observation-form"><label>实验条件<select name="condition_id">${conditions.map(condition => `<option value="${condition.id}" data-batch="${condition.batchId}">${escapeHTML(condition.label)} · pH ${condition.ph}</option>`).join("")}</select></label><input type="hidden" name="batch_id" value="${conditions[0].batchId}"/><div class="two-col"><label>晶体数量<input name="crystal_count" type="number" value="4" min="0"/></label><label>尺寸 (μm)<input name="size_micron" type="number" value="48" min="0"/></label></div><div class="two-col"><label>完整度 (0-1)<input name="integrity" type="number" value="0.76" min="0" max="1" step="0.01"/></label><label>双折射 (0-1)<input name="birefringence" type="number" value="0.42" min="0" max="1" step="0.01"/></label></div><div class="two-col"><label>观察置信度<input name="confidence" type="number" value="0.86" min="0" max="1" step="0.01"/></label><label>形态描述<input name="morphology" value="清晰四方双锥"/></label></div><button class="primary" type="submit">提交观察证据 <span>→</span></button></form>` : `<div class="empty"><span>✦</span><strong>等待筛选条件</strong><small>启动条件矩阵后才能回填晶体形态</small></div>`}</section><section class="panel"><div class="panel-heading"><div><span class="eyebrow">OBSERVATION STREAM</span><h3>晶体证据流</h3></div><span class="count">${state.observations.length} 条记录</span></div>${state.observations.length ? `<div class="observation-list">${state.observations.map(item => `<article class="observation-card"><div class="observation-score"><strong>${Math.round(item.confidence * 100)}</strong><small>置信度</small></div><div><strong>${escapeHTML(item.morphology || "未命名形态")}</strong><small>${item.crystal_count} 颗 · ${item.size_micron} μm · 完整度 ${item.integrity}</small><p>${escapeHTML(item.reason)}</p></div>${badge(item.status)}</article>`).join("")}</div>` : `<div class="empty"><span>✦</span><strong>还没有观察记录</strong><small>提交一条观察后，系统会判定候选或复筛路径</small></div>`}</section></div>`;
}

function diffractionPage(): string {
  const candidates = state.observations.filter(item => item.status === "candidate" || item.status === "review");
  return `<div class="page-grid"><section class="panel form-panel"><div class="panel-heading"><div><span class="eyebrow">BEAMLINE QUALITY</span><h3>录入衍射统计</h3></div><span class="rule-chip">三项同时达标</span></div>${candidates.length ? `<form id="diffraction-form"><label>晶体观察<select name="observation_id">${candidates.map(item => `<option value="${item.id}">${escapeHTML(item.morphology || item.id.slice(-8))} · ${statusLabel(item.status)}</option>`).join("")}</select></label><div class="two-col"><label>束线<input name="beamline" value="BL13-2"/></label><label>分辨率 (Å)<input name="resolution" type="number" value="2.35" step="0.01"/></label></div><div class="two-col"><label>完整度 (%)<input name="completeness" type="number" value="96" step="0.1"/></label><label>I/σ(I)<input name="signal" type="number" value="8.4" step="0.1"/></label></div><div class="two-col"><label>冗余度<input name="redundancy" type="number" value="3.2" step="0.1"/></label><label>温度 (K)<input name="temperature" type="number" value="100"/></label></div><button class="primary" type="submit">计算质量评估 <span>→</span></button></form>` : `<div class="empty"><span>◌</span><strong>没有可上机观察</strong><small>先提交达到候选或待复核状态的晶体观察</small></div>`}</section><section class="panel"><div class="panel-heading"><div><span class="eyebrow">ASSESSMENT BOARD</span><h3>质量评估结果</h3></div><span class="count">${state.assessments.length} 条评估</span></div>${state.assessments.length ? `<div class="assessment-list">${state.assessments.map(item => `<article class="assessment-card"><div class="score-ring"><strong>${Math.round(item.score * 100)}</strong><small>score</small></div><div class="assessment-main"><div><strong>评估 ${escapeHTML(item.id.slice(-8))}</strong>${badge(item.status)}</div><p>${escapeHTML(item.next_action)}</p><div class="rule-results">${item.passed_rules.map(rule => `<span class="pass">✓ ${escapeHTML(rule)}</span>`).join("")}${item.failed_rules.map(rule => `<span class="fail">× ${escapeHTML(rule)}</span>`).join("")}</div></div></article>`).join("")}</div>` : `<div class="empty"><span>◌</span><strong>还没有衍射质量结果</strong><small>录入统计后会生成可解释的质量结论</small></div>`}</section></div>`;
}

function reviewsPage(): string {
  const pending = state.recommendations.filter(item => item.decision === "pending");
  return `<section class="panel"><div class="panel-heading"><div><span class="eyebrow">SECOND SCIENTIST REVIEW</span><h3>复筛建议与独立复核</h3></div><span class="count">${pending.length} 条待处理</span></div>${state.recommendations.length ? `<div class="review-list">${state.recommendations.map(item => `<article class="review-card"><div class="review-mark">${item.decision === "pending" ? "!" : "✓"}</div><div class="review-body"><div class="review-title"><strong>建议 ${escapeHTML(item.id.slice(-8))}</strong>${badge(item.decision)}</div><p>${escapeHTML(item.reason)}</p><small>${escapeHTML(item.protectant_plan)}</small>${item.decision === "pending" ? `<div class="review-actions"><input data-reviewer="${item.id}" placeholder="复核人姓名"/><button class="approve" data-approve="${item.id}">批准路径</button><button class="return" data-return="${item.id}">退回复筛</button></div>` : `<div class="reviewer">复核人：${escapeHTML(item.reviewer || "未记录")}</div>`}</div></article>`).join("")}</div>` : `<div class="empty"><span>✓</span><strong>复核队列为空</strong><small>低置信度观察、衍射不足或保护剂不兼容会进入这里</small></div>`}</section>`;
}

function formatDate(value: string): string {
  if (!value) return "刚刚";
  return new Date(value).toLocaleString("zh-CN", { month: "numeric", day: "numeric", hour: "2-digit", minute: "2-digit" });
}

function formNumber(form: HTMLFormElement, name: string): number {
  return Number(new FormData(form).get(name) ?? 0);
}

function bindEvents(): void {
  document.querySelectorAll<HTMLElement>("[data-page]").forEach(button => button.addEventListener("click", () => {
    state.page = button.dataset.page ?? "overview"; state.notice = ""; render();
  }));
  document.querySelector("#refresh")?.addEventListener("click", () => void refresh());
  document.querySelector("#clear-notice")?.addEventListener("click", () => { state.notice = ""; render(); });
  document.querySelector<HTMLFormElement>("#sample-form")?.addEventListener("submit", async event => {
    event.preventDefault(); const form = event.currentTarget as HTMLFormElement; const data = new FormData(form);
    try {
      await request(route(apiPaths.samples), { method: "POST", body: JSON.stringify({
        name: data.get("name"), buffer: data.get("buffer"), purity: formNumber(form, "purity"),
        aggregation: formNumber(form, "aggregation"), concentration: formNumber(form, "concentration"),
        stability_score: formNumber(form, "stability_score"),
      })}); state.notice = "样品已提交，前端已重新读取质量门禁状态"; await refresh();
    } catch (error) { state.notice = error instanceof Error ? error.message : "样品提交失败"; render(); }
  });
  document.querySelector<HTMLFormElement>("#batch-form")?.addEventListener("submit", async event => {
    event.preventDefault(); const form = event.currentTarget as HTMLFormElement; const data = new FormData(form);
    const list = (name: string) => String(data.get(name) ?? "").split(",").map(item => Number(item.trim())).filter(item => Number.isFinite(item));
    try {
      await request(route(apiPaths.batches), { method: "POST", body: JSON.stringify({
        sample_id: data.get("sample_id"), base_label: data.get("base_label"), ph_values: list("ph_values"),
        precipitant: data.get("precipitant"), precipitant_values: list("precipitant_values"),
        salt: data.get("salt"), salt_molar: formNumber(form, "salt_molar"), additive: data.get("additive"),
        temperature: formNumber(form, "temperature"), notes: "web matrix",
      })}); state.notice = "条件矩阵已生成并启动"; await refresh();
    } catch (error) { state.notice = error instanceof Error ? error.message : "批次提交失败"; render(); }
  });
  const conditionSelect = document.querySelector<HTMLSelectElement>("#observation-form select[name=condition_id]");
  conditionSelect?.addEventListener("change", () => {
    const selected = conditionSelect.options[conditionSelect.selectedIndex];
    const batch = document.querySelector<HTMLInputElement>("#observation-form input[name=batch_id]");
    if (batch && selected.dataset.batch) batch.value = selected.dataset.batch;
  });
  document.querySelector<HTMLFormElement>("#observation-form")?.addEventListener("submit", async event => {
    event.preventDefault(); const form = event.currentTarget as HTMLFormElement; const data = new FormData(form);
    try {
      await request(route(apiPaths.observations), { method: "POST", body: JSON.stringify({
        batch_id: data.get("batch_id"), condition_id: data.get("condition_id"), crystal_count: formNumber(form, "crystal_count"),
        size_micron: formNumber(form, "size_micron"), integrity: formNumber(form, "integrity"),
        birefringence: formNumber(form, "birefringence"), confidence: formNumber(form, "confidence"), morphology: data.get("morphology"),
      })}); state.notice = "晶体观察已提交，状态与复核队列已更新"; await refresh();
    } catch (error) { state.notice = error instanceof Error ? error.message : "观察提交失败"; render(); }
  });
  document.querySelector<HTMLFormElement>("#diffraction-form")?.addEventListener("submit", async event => {
    event.preventDefault(); const form = event.currentTarget as HTMLFormElement; const data = new FormData(form);
    try {
      await request(route(apiPaths.diffraction), { method: "POST", body: JSON.stringify({
        observation_id: data.get("observation_id"), beamline: data.get("beamline"), resolution: formNumber(form, "resolution"),
        completeness: formNumber(form, "completeness"), signal: formNumber(form, "signal"),
        redundancy: formNumber(form, "redundancy"), temperature: formNumber(form, "temperature"),
      })}); state.notice = "衍射统计已评分，质量评估已生成"; await refresh();
    } catch (error) { state.notice = error instanceof Error ? error.message : "衍射提交失败"; render(); }
  });
  document.querySelectorAll<HTMLButtonElement>("[data-approve]").forEach(button => button.addEventListener("click", () => void decideReview(button.dataset.approve!, "approve")));
  document.querySelectorAll<HTMLButtonElement>("[data-return]").forEach(button => button.addEventListener("click", () => void decideReview(button.dataset.return!, "return")));
}

async function decideReview(id: string, decision: string): Promise<void> {
  const reviewer = document.querySelector<HTMLInputElement>(`[data-reviewer="${id}"]`)?.value ?? "实验室复核员";
  try {
    await request(route(apiPaths.reviews), { method: "POST", body: JSON.stringify({ recommendation_id: id, reviewer, decision, reason: "建议调整条件后再次观察" })});
    state.notice = "独立复核结果已保存"; await refresh();
  } catch (error) { state.notice = error instanceof Error ? error.message : "复核提交失败"; render(); }
}

render();
void refresh();
