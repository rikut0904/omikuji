// =========================
// 小さなルーター (History API)
// =========================
const routes = {
    "/": renderHome,
    "/omikuji": () => renderKuji({ title: "おみくじ", api: "/api/omikuji" }),
    "/koi-omikuji": () => renderKuji({ title: "恋おみくじ", api: "/api/koi-omikuji" }),
};


const view = () => document.getElementById("view");


function navigate(path) {
    const fn = routes[path] || routes["/"];
    if (location.pathname !== path) history.pushState({}, "", path);
    fn();
}


window.addEventListener("popstate", () => {
    const fn = routes[location.pathname] || routes["/"]; fn();
});


document.addEventListener("click", (e) => {
    const a = e.target.closest("a[data-link]");
    if (!a) return;
    e.preventDefault();
    navigate(new URL(a.href).pathname);
});


// =========================
// ビュー
// =========================
function renderHome() {
    view().innerHTML = `
    <h1>どちらを引きますか？</h1>
    <div class="grid" style="margin-top: 16px;">
    <div class="card">
    <h3>おみくじ</h3>
    <p>通常の運勢を占います。</p>
    <button class="btn primary" data-go="/omikuji">引きに行く</button>
    </div>
    <div class="card">
    <h3>恋おみくじ</h3>
    <p>恋に関する運勢を占います。</p>
    <button class="btn primary" data-go="/koi-omikuji">引きに行く</button>
    </div>
    </div>`;


    view().querySelectorAll("[data-go]").forEach(btn => btn.addEventListener("click", () => navigate(btn.dataset.go)));
}


async function fetchKuji(api) {
    const res = await fetch(api, { cache: "no-store" });
    if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
    return res.json();
}


function renderLoading(title) {
    view().innerHTML = `
    <div class="row"><h1>${title}</h1><span class="badge">取得中…</span></div>
    <div class="result"><span class="loading" aria-live="polite"><span class="dot"></span><span class="dot"></span><span class="dot"></span>データを呼び出しています…</span></div>`;
}


function normalizeResult(data) {
    // 期待構造: { omikuji: string, description: string }
    const name = data?.omikuji ?? data?.Name ?? data?.name ?? data?.result ?? "結果";
    const description = data?.description ?? data?.Description ?? data?.descriptions ?? "";
    const notes = Array.isArray(description) ? description : (typeof description === 'string' ? [description] : []);
    return { name, notes };
}


function renderKuji({ title, api }) {
    renderLoading(title);
    fetchKuji(api).then(data => {
        const { name, notes } = normalizeResult(data);
        view().innerHTML = `
            <div class="row">
                <h1>${title}</h1>
                <button class="btn" onclick="location.reload()">もう一度</button>
            </div>
            <div class="result">
                <div style="font-size: 1.8rem; font-weight: bold; margin-bottom: 12px;">
                    結果: <span class="badge">${name}</span>
                </div>
                <p>${notes.join(' ')}</p>
            </div>
        `;
    }).catch(err => {
        view().innerHTML = `
            <h1>${title}</h1>
            <div class="result" style="color: #ff6b6b;">
                エラーが発生しました: ${err.message}
            </div>
        `;
    });
}


// =========================
// 初期化
// =========================
function boot() {
    // 年を表示
    const yearElem = document.getElementById("y");
    if (yearElem) yearElem.textContent = new Date().getFullYear();
    // 初回ルーティング
    const fn = routes[location.pathname] || routes["/"];
    fn();
}

document.addEventListener('DOMContentLoaded', boot);