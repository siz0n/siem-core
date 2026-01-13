const $ = (id) => document.getElementById(id);

function setMsg(text, ok = false) { // print for user
    const el = $("msg");
    el.textContent = text;
    el.className = "msg " + (ok ? "ok" : "bad");
    el.style.display = "block";
}

function basicToken(u, p) {
    // base64("user:pass") для BasicAuth
    return btoa(u + ":" + p);
}

async function ping(authToken) {
    // Проверяем, что сервер жив и что BasicAuth пройдёт
    const res = await fetch("/health", {
        headers: {
            "Authorization": "Basic " + authToken,
            "Accept": "application/json"
        }
    });
    return res.ok;
}

$("form").addEventListener("submit", async (e) => {
    e.preventDefault();

    const u = $("user").value.trim();
    const p = $("pass").value;

    if (!u || !p) {
        setMsg("Введите логин и пароль");
        return;
    }

    $("btn").disabled = true;

    try {
        const token = basicToken(u, p);
        const ok = await ping(token);

        if (!ok) {
            setMsg("Неверные данные или сервер недоступен");
            return;
        }

        localStorage.setItem("siem_basic_token", token);
        setMsg("Успешно. Перехожу на dashboard…", true);


        setTimeout(() => location.href = "/dashboard", 350);
    } catch (err) {
        setMsg(err?.message || "Ошибка");
    } finally {
        $("btn").disabled = false;
    }
});

// Если уже есть токен — подсказка (без автоперехода)
const existing = localStorage.getItem("siem_basic_token");
if (existing) {
    setMsg("Token уже сохранён.", true);
}
