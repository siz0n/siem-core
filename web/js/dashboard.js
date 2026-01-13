const $ = (id) => document.getElementById(id);

function esc(s) {
    return (s ?? "").toString()
        .replaceAll("&", "&amp;")
        .replaceAll("<", "&lt;")
        .replaceAll(">", "&gt;");
}

function setMeta(t) { $("meta").textContent = t; }

// Logout
$("btnLogout").addEventListener("click", () => {
    localStorage.removeItem("siem_basic_token");
    location.href = "/login";
});

function getAuthHeader() {
    const t = localStorage.getItem("siem_basic_token");
    return t ? ("Basic " + t) : "";
}

async function apiGet(path) {
    const auth = getAuthHeader();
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

function qs() { // собираем для окна времени
    // параметр: ?window=24 или ?window=all
    const p = new URLSearchParams();
    p.set("window", $("window").value);
    return p.toString();
}

// графики
let chTopTypes = null;
let chSeverity = null;
let chSources = null;
let chByHour = null;

function makeBar(ctx, labels, values, horizontal = false) { // создание стоб диаграммы
    return new Chart(ctx, {
        type: 'bar',
        data: {
            labels,
            datasets: [{ label: 'count', data: values }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: { legend: { display: false } },
            indexAxis: horizontal ? 'y' : 'x',
            scales: { y: { beginAtZero: true } }
        }
    });
}

function makePie(ctx, labels, values) { // круговая диаграмма
    return new Chart(ctx, {
        type: 'doughnut',
        data: { labels, datasets: [{ data: values }] },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: { legend: { position: 'bottom' } }
        }
    });
}

function updateChart(existing, makeFn) { // безопасная перерисовка

    if (existing) existing.destroy();
    return makeFn();
}

//  Renderers  таблиц
function renderAgents(items) {
    const tb = $("agentsBody");
    tb.innerHTML = "";
    $("kpiAgents").textContent = String(items.length);

    for (const r of items) {
        const tr = document.createElement("tr");
        tr.innerHTML = `<td>${esc(r.agent_id)}</td><td>${esc(r.hostname)}</td><td>${esc(r.last_seen)}</td>`;
        tb.appendChild(tr);
    }
    $("agentsMeta").textContent = `items: ${items.length}`;
}

function renderLogins(items) {
    const tb = $("loginsBody");
    tb.innerHTML = "";
    for (const r of items) {
        const tr = document.createElement("tr");
        tr.innerHTML = `<td>${esc(r.timestamp)}</td><td>${esc(r.user)}</td><td>${esc(r.hostname)}</td><td>${esc(r.event_type)}</td>`;
        tb.appendChild(tr);
    }
}

function renderHosts(items) {
    const tb = $("hostsBody");
    tb.innerHTML = "";
    for (const r of items) {
        const tr = document.createElement("tr");
        tr.innerHTML = `<td>${esc(r.hostname)}</td><td>${r.count}</td>`;
        tb.appendChild(tr);
    }
}

function renderTopUsers(items) {
    const tb = $("usersBody");
    tb.innerHTML = "";
    for (const r of items) {
        const tr = document.createElement("tr");
        tr.innerHTML = `<td>${esc(r.user)}</td><td>${r.count}</td>`;
        tb.appendChild(tr);
    }
}

// загрузка всех окон
async function reloadAll() {
    const win = $("window").value;
    setMeta("loading...");
    const started = performance.now();

    const [
        agents,
        logins,
        hosts,
        topTypes,
        severity,
        topUsers,
        topSources,
        byHour
    ] = await Promise.all([ // все запросы парралельно
        apiGet("/api/dashboard/active-agents?" + qs()),
        apiGet("/api/dashboard/last-logins?" + qs()),
        apiGet("/api/dashboard/hosts?" + qs()),
        apiGet("/api/dashboard/top-types?" + qs()),
        apiGet("/api/dashboard/severity?" + qs()),
        apiGet("/api/dashboard/top-users?" + qs()),
        apiGet("/api/dashboard/top-processes?" + qs()),
        apiGet("/api/dashboard/events-by-hour?" + qs()),
    ]);

    renderAgents(agents.items || []);
    renderLogins(logins.items || []);
    renderHosts(hosts.items || []);
    renderTopUsers(topUsers.items || []);

    const sevMap = severity.items || {};
    const total = Object.values(sevMap).reduce((a, b) => a + (b || 0), 0);
    const high = (sevMap.high || sevMap.High || 0);

    $("kpiTotal").textContent = String(total);
    $("kpiHigh").textContent = String(high);

    // Top types chart
    const topTypesItems = topTypes.items || [];
    const ttLabels = topTypesItems.map(x => x.event_type);
    const ttVals = topTypesItems.map(x => x.count);
    chTopTypes = updateChart(chTopTypes, () =>
        makeBar($("chartTopTypes").getContext("2d"), ttLabels, ttVals, false)
    );

    // круговая диаграмма
    const sLabels = Object.keys(sevMap);
    const sVals = Object.values(sevMap);
    chSeverity = updateChart(chSeverity, () =>
        makePie($("chartSeverity").getContext("2d"), sLabels, sVals) // рисуем внутри canvas
    );

    // Sources chart
    const srcItems = topSources.items || [];
    const srcLabels = srcItems.map(x => x.source ?? "unknown");
    const srcVals = srcItems.map(x => x.count);
    chSources = updateChart(chSources, () =>
        makeBar($("chartSources").getContext("2d"), srcLabels, srcVals, true)
    );

    // By hour chart
    const bhItems = byHour.items || [];
    const bhLabels = bhItems.map(x => (x.hour || "").slice(11, 16)); // HH:MM
    const bhVals = bhItems.map(x => x.count);
    chByHour = updateChart(chByHour, () =>
        makeBar($("chartByHour").getContext("2d"), bhLabels, bhVals, false)
    );

    const ms = Math.round(performance.now() - started);
    setMeta(`ok | window=${win} | ${new Date().toLocaleTimeString()} | ${ms}ms`);
}

// Buttons 
$("btnReload").addEventListener("click", () => reloadAll().catch(e => alert(e.message)));
$("btnEvents").addEventListener("click", () => location.href = "/events");


$("btnInvestigateHigh").addEventListener("click", () => {
    const win = $("window").value;
    location.href = "/events#severity=high&window_hours=" + encodeURIComponent(win);
});

$("window").addEventListener("change", () => reloadAll().catch(e => alert(e.message)));

// initial
reloadAll().catch(e => alert(e.message));
