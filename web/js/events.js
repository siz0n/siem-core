const $ = (id) => document.getElementById(id);

function esc(s) { // защита от raw_log 
    return (s ?? "").toString()
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;");
}

function badge(sev) { // красивый severity
    const s = (sev || "unknown").toLowerCase(); // проверка  что не пустой
    const cls = ["low", "medium", "high"].includes(s) ? s : "unknown"; // проверка  что подходит
    return `<span class="badge ${cls}">${esc(cls)}</span>`; // возврат хтфл
}

// считаем высоту для подробной инф
function syncHeaderHeight() {
    const h = $("hdr").getBoundingClientRect().height;
    document.documentElement.style.setProperty("--header-h", Math.ceil(h) + "px");
}
window.addEventListener("resize", syncHeaderHeight);

function getAuth() { // достаем токен для логина
    const t = localStorage.getItem("siem_basic_token");
    return t ? ("Basic " + t) : "";
}

async function apiGet(path) { // проверка на логин
    const auth = getAuth();
    if (!auth) {
        location.href = "/login";
        throw new Error("Not logged in");
    }

    const res = await fetch(path, {
        headers: { "Accept": "application/json", "Authorization": auth }
    });

    if (!res.ok) {
        if (res.status === 401) {
            localStorage.removeItem("siem_basic_token");
            location.href = "/login";
        }
        throw new Error("HTTP " + res.status + " " + await res.text());
    }
    return await res.json();
}

function setMeta(text) { $("meta").textContent = text; } // принт статуса

function buildParams(page) { // сборка запроса
    const p = new URLSearchParams();
    p.set("page", String(page));
    p.set("page_size", $("page_size").value);
    p.set("window_hours", $("window_hours").value);

    const q = $("q").value.trim();
    if (q) p.set("q", q);

    const sev = $("severity").value;
    if (sev) p.set("severity", sev);

    const src = $("source").value;
    if (src) p.set("source", src);

    return p;
}

function readHashFilters() { // чтение фильтра
    const h = (location.hash || "").replace(/^#/, "");
    const out = {};
    if (!h) return out;

    for (const part of h.split("&")) {
        const [k, v] = part.split("=");
        if (k && v) out[decodeURIComponent(k)] = decodeURIComponent(v);
    }
    return out;
}

function renderRows(items) { // отрисовка таблица 
    const tb = $("tbody");
    tb.innerHTML = "";// чистим таблица

    for (const e of items) {
        const tr = document.createElement("tr");
        tr.dataset.id = e._id || "";
        tr.innerHTML = `
      <td>${esc(e.timestamp)}</td>
      <td>${badge(e.severity)}</td>
      <td>${esc(e.source)}</td>
      <td>${esc(e.event_type)}</td>
      <td>${esc(e.user)}</td>
      <td>${esc(e.hostname)}</td>
      <td>${esc(e.process)}</td>
    `;
        tr.addEventListener("click", () => openEvent(e._id));
        tb.appendChild(tr);
    }
}

async function loadPage(page) { // загрузка таблицы apply reload
    const params = buildParams(page);
    setMeta("loading...");

    const data = await apiGet("/api/events?" + params.toString());

    $("page").textContent = String(data.page || page);
    $("total").textContent = String(data.total ?? 0);
    $("showing").textContent = String((data.items || []).length);

    renderRows(data.items || []);
    setMeta(`ok (${new Date().toLocaleTimeString()})`);
}

async function openEvent(id) { // открытие event
    if (!id) return;

    const data = await apiGet("/api/events/" + encodeURIComponent(id));
    const e = data.item || data;

    $("kv").innerHTML = "";
    const kv = [
        ["_id", e._id],
        ["timestamp", e.timestamp],
        ["agent_id", e.agent_id],
        ["hostname", e.hostname],
        ["source", e.source],
        ["event_type", e.event_type],
        ["severity", e.severity],
        ["user", e.user],
        ["process", e.process],
        ["command", e.command],
    ];

    for (const [k, v] of kv) {
        const a = document.createElement("div"); a.textContent = k;
        const b = document.createElement("div"); b.textContent = (v ?? "");
        $("kv").appendChild(a);
        $("kv").appendChild(b);
    }

    $("raw").textContent = e.raw_log || "";

    $("drawerBack").style.display = "block";
    $("drawer").style.display = "block";
}

function closeDrawer() {
    $("drawerBack").style.display = "none";
    $("drawer").style.display = "none";
}

function exportUrl(format) { // подготовка ссылки на выхоd
    const params = buildParams(1);
    params.delete("page");
    params.delete("page_size");
    params.set("format", format);
    return "/api/events/export?" + params.toString();
}

let currentPage = 1;

//  Buttons / Actions 
$("btnApply").addEventListener("click", () => {
    currentPage = 1;
    loadPage(currentPage).catch(err => alert(err.message));
});

$("btnReset").addEventListener("click", () => {
    $("q").value = "";
    $("severity").value = "";
    $("source").value = "";
    $("window_hours").value = "24";
    $("page_size").value = "50";

    currentPage = 1;
    loadPage(currentPage).catch(err => alert(err.message));
});

$("btnPrev").addEventListener("click", () => {
    if (currentPage > 1) {
        currentPage--;
        loadPage(currentPage).catch(err => alert(err.message));
    }
});

$("btnNext").addEventListener("click", () => {
    currentPage++;
    loadPage(currentPage).catch(err => alert(err.message));
});

$("btnClose").addEventListener("click", closeDrawer);
$("drawerBack").addEventListener("click", closeDrawer);

document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") closeDrawer();
});
//  навигация
$("btnToDash").addEventListener("click", () => location.href = "/dashboard");

$("btnLogout").addEventListener("click", () => {
    localStorage.removeItem("siem_basic_token");
    location.href = "/login";
});

$("btnExportJSON").addEventListener("click", () => { location.href = exportUrl("json"); });
$("btnExportCSV").addEventListener("click", () => { location.href = exportUrl("csv"); });


const hf = readHashFilters();
if (hf.severity) $("severity").value = hf.severity;
if (hf.window_hours) $("window_hours").value = hf.window_hours;

// init самый низ
syncHeaderHeight();
loadPage(currentPage).catch(err => alert(err.message));
