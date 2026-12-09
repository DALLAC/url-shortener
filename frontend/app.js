"use strict";

const $ = id => document.getElementById(id);
const storageKey = "korotko.profile.v1";
const plans = { 1: { name: "Free", limit: 2 }, 2: { name: "Premium", limit: 5 } };
let state;
try {
    state = JSON.parse(localStorage.getItem(storageKey));
} catch {
    state = null;
}
if (!state || !Number.isInteger(state.userId) || !plans[state.planId] || !Array.isArray(state.links)) {
    state = { userId: (crypto.getRandomValues(new Uint32Array(1))[0] % 2000000000) + 1, planId: 1, links: [] };
}
let selectedCode = null;
let toastTimer;
let createdCode = null;

function save() {
    localStorage.setItem(storageKey, JSON.stringify(state));
}

function shortURL(code) {
    const url = new URL(location.origin);
    url.port = "8082";
    url.pathname = "/" + encodeURIComponent(code);
    return url.href;
}

async function api(path, method = "GET", body) {
    const options = { method, headers: { Accept: "application/json" } };
    if (body !== undefined) {
        options.headers["Content-Type"] = "application/json";
        options.body = JSON.stringify(body);
    }
    const response = await fetch("/api/v1/" + path, options);
    const text = await response.text();
    let result;
    try { result = text ? JSON.parse(text) : {}; } catch { result = {}; }
    if (!response.ok) {
        throw new Error(result.message || "Ошибка сервера (" + response.status + ")");
    }
    return result;
}

function notify(message, error = false) {
    const toast = $("toast");
    toast.textContent = message;
    toast.classList.toggle("error", error);
    toast.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toast.hidden = true, 4500);
}

function node(tag, className, value) {
    const element = document.createElement(tag);
    if (className) element.className = className;
    if (value !== undefined) element.textContent = value;
    return element;
}

function action(label, handler, className = "") {
    const button = node("button", "action " + className, label);
    button.type = "button";
    button.addEventListener("click", handler);
    return button;
}

async function copy(code) {
    const url = shortURL(code);
    try {
        await navigator.clipboard.writeText(url);
        notify("Ссылка скопирована");
    } catch {
        const input = document.createElement("textarea");
        input.value = url;
        input.style.position = "fixed";
        input.style.opacity = "0";
        document.body.append(input);
        input.select();
        const ok = document.execCommand("copy");
        input.remove();
        notify(ok ? "Ссылка скопирована" : "Не удалось скопировать ссылку", !ok);
    }
}

function formatDate(value) {
    const date = new Date(value);
    if (!value || Number.isNaN(date.getTime())) return "—";
    return new Intl.DateTimeFormat("ru-RU", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" }).format(date);
}

function render() {
    const plan = plans[state.planId];
    const active = state.links.filter(link => link.isActive).length;
    const total = state.links.reduce((sum, link) => sum + Number(link.clickCount || 0), 0);
    const latest = state.links.map(link => link.lastClickedAt).filter(Boolean).sort().at(-1);
    $("sidebar-plan").textContent = plan.name;
    $("sidebar-quota").textContent = active + " из " + plan.limit + " ссылок";
    $("sidebar-meter").style.width = Math.min(100, active / plan.limit * 100) + "%";
    $("active-count").textContent = active;
    $("limit-caption").textContent = "Лимит: " + plan.limit;
    $("click-count").textContent = new Intl.NumberFormat("ru-RU").format(total);
    $("last-click").textContent = formatDate(latest);
    $("last-click-caption").textContent = latest ? "Последнее событие из API" : "Пока без переходов";
    $("profile-id").textContent = "ID " + state.userId;
    document.querySelectorAll("[data-plan]").forEach(card => {
        const current = Number(card.dataset.plan) === state.planId;
        card.classList.toggle("active-plan", current);
        card.querySelector(".plan-status").textContent = current ? "Текущий" : "";
        const button = card.querySelector("button");
        button.disabled = current;
        button.textContent = current ? "Активен" : "Выбрать " + plans[card.dataset.plan].name;
    });

    const filter = $("filter").value;
    const links = state.links.filter(link => filter === "all" || (filter === "active" ? link.isActive : !link.isActive));
    const rows = $("link-rows");
    rows.replaceChildren();
    $("empty").hidden = links.length > 0;
    $("empty").querySelector("strong").textContent = state.links.length ? "Нет ссылок в этой категории" : "Здесь будут ваши ссылки";
    $("empty").querySelector("p").textContent = state.links.length ? "Выберите другой фильтр." : "Создайте первую короткую ссылку выше.";
    for (const link of links) {
        const row = node("tr");
        const urlCell = node("td");
        const anchor = node("a", "short-link", shortURL(link.shortCode).replace(/^https?:\/\//, ""));
        anchor.href = shortURL(link.shortCode);
        anchor.target = "_blank";
        anchor.rel = "noopener noreferrer";
        const original = node("span", "original", link.originalUrl);
        original.title = link.originalUrl;
        urlCell.append(anchor, original);
        const count = node("td");
        count.append(node("span", "count", new Intl.NumberFormat("ru-RU").format(Number(link.clickCount || 0))));
        const status = node("td");
        status.append(node("span", "status" + (link.isActive ? "" : " off"), link.isActive ? "Активна" : "Отключена"));
        const actionsCell = node("td");
        const actions = node("div", "actions");
        actions.append(action("Копировать", () => copy(link.shortCode)));
        if (link.isActive) {
            actions.append(action("Изменить", () => openEdit(link)));
            actions.append(action("Отключить", () => openDisable(link), "disable"));
        }
        actionsCell.append(actions);
        row.append(urlCell, count, status, actionsCell);
        rows.append(row);
    }
}

async function refreshStats(silent = false) {
    const results = await Promise.allSettled(state.links.map(async link => {
        const stats = await api("link/" + encodeURIComponent(link.shortCode) + "/stats");
        link.clickCount = stats.clickCount || "0";
        link.lastClickedAt = stats.lastClickedAt || null;
    }));
    save();
    render();
    if (!silent) {
        const failed = results.filter(result => result.status === "rejected").length;
        notify(failed ? "Не удалось обновить часть статистики" : "Статистика обновлена", failed > 0);
    }
}

function openEdit(link) {
    selectedCode = link.shortCode;
    $("edit-code").textContent = shortURL(link.shortCode);
    $("edit-url").value = link.originalUrl;
    $("edit-dialog").showModal();
}

function openDisable(link) {
    selectedCode = link.shortCode;
    $("disable-dialog").showModal();
}

$("create-form").addEventListener("submit", async event => {
    event.preventDefault();
    const button = $("create-button");
    const input = $("original-url");
    $("create-feedback").textContent = "";
    const originalUrl = input.value.trim();
    if (!/^https?:\/\//i.test(originalUrl)) {
        $("create-feedback").textContent = "Укажите адрес с http:// или https://";
        return;
    }
    button.disabled = true;
    try {
        const result = await api("link", "POST", { userId: String(state.userId), originalUrl });
        if (!result.link || !result.link.shortCode) throw new Error("Сервер не вернул ссылку");
        state.links.unshift({ shortCode: result.link.shortCode, originalUrl: result.link.originalUrl, isActive: result.link.isActive, clickCount: "0", lastClickedAt: null });
        createdCode = result.link.shortCode;
        $("created-url").href = shortURL(createdCode);
        $("created-url").textContent = shortURL(createdCode);
        $("created").hidden = false;
        input.value = "";
        save();
        render();
        notify("Короткая ссылка создана");
    } catch (error) {
        $("create-feedback").textContent = error.message;
    } finally {
        button.disabled = false;
    }
});

$("edit-form").addEventListener("submit", async event => {
    event.preventDefault();
    const button = event.currentTarget.querySelector("[type=submit]");
    const link = state.links.find(item => item.shortCode === selectedCode);
    if (!link) return;
    const originalUrl = $("edit-url").value.trim();
    if (!/^https?:\/\//i.test(originalUrl)) {
        notify("Введите адрес HTTP или HTTPS", true);
        return;
    }
    button.disabled = true;
    try {
        await api("link/" + encodeURIComponent(link.shortCode), "PUT", { userId: String(state.userId), originalUrl });
        link.originalUrl = originalUrl;
        save();
        render();
        $("edit-dialog").close();
        notify("Адрес изменён");
    } catch (error) {
        notify(error.message, true);
    } finally {
        button.disabled = false;
    }
});

$("disable-form").addEventListener("submit", async event => {
    event.preventDefault();
    const button = event.currentTarget.querySelector("[type=submit]");
    const link = state.links.find(item => item.shortCode === selectedCode);
    if (!link) return;
    button.disabled = true;
    try {
        await api("link/" + encodeURIComponent(link.shortCode) + "/disable", "POST", { userId: String(state.userId) });
        link.isActive = false;
        save();
        render();
        $("disable-dialog").close();
        notify("Ссылка отключена");
    } catch (error) {
        notify(error.message, true);
    } finally {
        button.disabled = false;
    }
});

document.querySelectorAll("[data-switch]").forEach(button => button.addEventListener("click", async () => {
    const planId = Number(button.dataset.switch);
    document.querySelectorAll("[data-switch]").forEach(item => item.disabled = true);
    try {
        await api("subscription", "POST", { userId: String(state.userId), planId: String(planId) });
        state.planId = planId;
        save();
        notify("Тариф " + plans[planId].name + " подключён");
    } catch (error) {
        notify(error.message, true);
    } finally {
        render();
    }
}));

$("copy-created").addEventListener("click", () => { if (createdCode) copy(createdCode); });
$("filter").addEventListener("change", render);
$("refresh").addEventListener("click", () => refreshStats());
$("refresh-links").addEventListener("click", () => refreshStats());
$("cancel-edit").addEventListener("click", () => $("edit-dialog").close());
$("close-edit").addEventListener("click", () => $("edit-dialog").close());
$("cancel-disable").addEventListener("click", () => $("disable-dialog").close());
$("close-disable").addEventListener("click", () => $("disable-dialog").close());
document.querySelectorAll(".nav-link").forEach(link => link.addEventListener("click", () => {
    document.querySelectorAll(".nav-link").forEach(item => item.classList.toggle("selected", item === link));
}));
save();
render();
refreshStats(true);
setInterval(() => refreshStats(true), 15000);
