const state = {
  sessions: [],
  selectedSessionId: null,
  session: null,
};

const elements = {
  sessionList: document.getElementById("session-list"),
  emptyState: document.getElementById("empty-state"),
  sessionView: document.getElementById("session-view"),
  sessionStatus: document.getElementById("session-status"),
  sessionTitle: document.getElementById("session-title"),
  sessionSubtitle: document.getElementById("session-subtitle"),
  currentPhase: document.getElementById("current-phase"),
  currentRound: document.getElementById("current-round"),
  terrorLevel: document.getElementById("terror-level"),
  actionCount: document.getElementById("action-count"),
  investigatorCards: document.getElementById("investigator-cards"),
  actionLog: document.getElementById("action-log"),
  toast: document.getElementById("toast"),
  startSession: document.getElementById("start-session"),
  advancePhase: document.getElementById("advance-phase"),
  createSessionForm: document.getElementById("create-session-form"),
  noteForm: document.getElementById("note-form"),
  moveForm: document.getElementById("move-form"),
  adjustForm: document.getElementById("adjust-form"),
  drawForm: document.getElementById("draw-form"),
  refreshSessions: document.getElementById("refresh-sessions"),
};

document.addEventListener("DOMContentLoaded", () => {
  wireEvents();
  loadSessions();
});

function wireEvents() {
  elements.refreshSessions.addEventListener("click", () => loadSessions());

  elements.createSessionForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const investigators = String(form.get("investigators") || "")
      .split(",")
      .map((value) => value.trim())
      .filter(Boolean);

    const session = await api("/api/v1/sessions", {
      method: "POST",
      body: JSON.stringify({
        ancient_one_id: String(form.get("ancientOneId") || "").trim(),
        investigator_names: investigators,
      }),
    });

    event.currentTarget.reset();
    toast("Сессия создана");
    await loadSessions(session.id);
  });

  elements.startSession.addEventListener("click", async () => {
    if (!state.selectedSessionId) {
      return;
    }

    await api(`/api/v1/sessions/${state.selectedSessionId}/start`, { method: "POST" });
    toast("Сессия начата");
    await refreshSelectedSession();
  });

  elements.advancePhase.addEventListener("click", async () => {
    if (!state.selectedSessionId) {
      return;
    }

    await api(`/api/v1/sessions/${state.selectedSessionId}/advance`, { method: "POST" });
    toast("Фаза переключена");
    await refreshSelectedSession();
  });

  elements.noteForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    await submitSessionAction(event.currentTarget, `/api/v1/sessions/${state.selectedSessionId}/note`, {
      investigator_id: valueOf(event.currentTarget, "investigatorId"),
      text: valueOf(event.currentTarget, "text"),
    });
  });

  elements.moveForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    await submitSessionAction(event.currentTarget, `/api/v1/sessions/${state.selectedSessionId}/move`, {
      investigator_id: valueOf(event.currentTarget, "investigatorId"),
      location_id: valueOf(event.currentTarget, "locationId"),
      note: valueOf(event.currentTarget, "note"),
    });
  });

  elements.adjustForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    await submitSessionAction(event.currentTarget, `/api/v1/sessions/${state.selectedSessionId}/adjust`, {
      investigator_id: valueOf(event.currentTarget, "investigatorId"),
      stamina_delta: numberOf(event.currentTarget, "staminaDelta"),
      sanity_delta: numberOf(event.currentTarget, "sanityDelta"),
      dollars_delta: numberOf(event.currentTarget, "dollarsDelta"),
      clue_tokens_delta: numberOf(event.currentTarget, "clueTokensDelta"),
      focus_points_delta: numberOf(event.currentTarget, "focusPointsDelta"),
      movement_points_delta: numberOf(event.currentTarget, "movementPointsDelta"),
      note: valueOf(event.currentTarget, "note"),
    });
  });

  elements.drawForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    await submitSessionAction(event.currentTarget, `/api/v1/sessions/${state.selectedSessionId}/draw`, {
      investigator_id: valueOf(event.currentTarget, "investigatorId"),
      deck: valueOf(event.currentTarget, "deck"),
      card_name: valueOf(event.currentTarget, "cardName"),
      note: valueOf(event.currentTarget, "note"),
    });
  });
}

async function submitSessionAction(form, url, payload) {
  if (!state.selectedSessionId) {
    return;
  }

  await api(url, {
    method: "POST",
    body: JSON.stringify(payload),
  });
  form.reset();
  setSelectDefaults();
  toast("Действие сохранено");
  await refreshSelectedSession();
}

async function loadSessions(preferredSessionId) {
  const sessions = await api("/api/v1/sessions");
  state.sessions = sessions;

  if (preferredSessionId) {
    state.selectedSessionId = preferredSessionId;
  } else if (!state.selectedSessionId && sessions.length > 0) {
    state.selectedSessionId = sessions[0].id;
  } else if (state.selectedSessionId && !sessions.find((session) => session.id === state.selectedSessionId)) {
    state.selectedSessionId = sessions[0]?.id || null;
  }

  renderSessionList();

  if (state.selectedSessionId) {
    await refreshSelectedSession();
  } else {
    renderEmptyState();
  }
}

async function refreshSelectedSession() {
  if (!state.selectedSessionId) {
    renderEmptyState();
    return;
  }

  state.session = await api(`/api/v1/sessions/${state.selectedSessionId}`);
  renderSession();
  renderSessionList();
}

function renderSessionList() {
  if (state.sessions.length === 0) {
    elements.sessionList.innerHTML = `<div class="session-item"><strong>Сессий пока нет</strong><p class="muted">Создайте свой первый стол слева.</p></div>`;
    return;
  }

  elements.sessionList.innerHTML = state.sessions
    .map((session) => {
      const isActive = session.id === state.selectedSessionId ? "active" : "";
      return `
        <article class="session-item ${isActive}" data-session-id="${session.id}">
          <strong>${escapeHtml(session.id)}</strong>
          <p class="muted">${prettyStatus(session.status)} • ${prettyPhase(session.turn.current_phase)} • Раунд ${session.turn.round}</p>
          <p class="muted">${session.investigators.map((investigator) => investigator.name).join(", ")}</p>
        </article>
      `;
    })
    .join("");

  elements.sessionList.querySelectorAll("[data-session-id]").forEach((node) => {
    node.addEventListener("click", async () => {
      state.selectedSessionId = node.getAttribute("data-session-id");
      await refreshSelectedSession();
    });
  });
}

function renderSession() {
  const session = state.session;
  if (!session) {
    renderEmptyState();
    return;
  }

  elements.emptyState.classList.add("hidden");
  elements.sessionView.classList.remove("hidden");

  elements.sessionStatus.textContent = prettyStatus(session.status);
  elements.sessionTitle.textContent = session.id;
  elements.sessionSubtitle.textContent = `${session.ancient_one.name} • ${session.investigators.length} сыщиков`;
  elements.currentPhase.textContent = prettyPhase(session.turn.current_phase);
  elements.currentRound.textContent = String(session.turn.round);
  elements.terrorLevel.textContent = String(session.board.terror_level);
  elements.actionCount.textContent = String(session.action_log.length);

  elements.startSession.disabled = session.status !== "setup";
  elements.advancePhase.disabled = session.status !== "in_progress";

  renderInvestigators(session.investigators);
  renderActionLog(session.action_log);
  populateInvestigatorSelects(session.investigators);
}

function renderInvestigators(investigators) {
  elements.investigatorCards.innerHTML = investigators
    .map((investigator) => `
      <article class="investigator-card">
        <h3>${escapeHtml(investigator.name)}</h3>
        <div class="investigator-meta">
          <span>ID: ${escapeHtml(investigator.id)}</span>
          <span>Локация: ${escapeHtml(prettyLocation(investigator.location_id))}</span>
        </div>
        <div class="resource-row">
          <span>Выносливость ${investigator.stamina}/${investigator.max_stamina || "?"}</span>
          <span>Рассудок ${investigator.sanity}/${investigator.max_sanity || "?"}</span>
        </div>
        <div class="resource-row">
          <span>$ ${investigator.dollars}</span>
          <span>Улики ${investigator.clue_tokens}</span>
          <span>Фокус ${investigator.focus_points}</span>
          <span>Движение ${investigator.movement_points}</span>
        </div>
      </article>
    `)
    .join("");
}

function renderActionLog(actions) {
  if (!actions.length) {
    elements.actionLog.innerHTML = `<div class="action-item"><strong>Действий пока нет</strong><p class="muted">Здесь начнут появляться ваши заметки и ходы с живого стола.</p></div>`;
    return;
  }

  elements.actionLog.innerHTML = actions
    .map((action) => `
      <article class="action-item">
        <header>
          <strong>${escapeHtml(action.summary)}</strong>
          <span class="action-meta">${prettyPhase(action.phase)} • Раунд ${action.round}</span>
        </header>
        <div class="action-meta">${escapeHtml(action.investigator_name || "Стол")} • ${new Date(action.created_at).toLocaleString("ru-RU")}</div>
        <p>${escapeHtml(actionDescription(action))}</p>
      </article>
    `)
    .join("");
}

function populateInvestigatorSelects(investigators) {
  const options = [
    `<option value="">Стол</option>`,
    ...investigators.map((investigator) => `<option value="${escapeHtml(investigator.id)}">${escapeHtml(investigator.name)}</option>`),
  ].join("");

  document.querySelectorAll("select[name='investigatorId']").forEach((select) => {
    const current = select.value;
    select.innerHTML = options;
    if ([...select.options].some((option) => option.value === current)) {
      select.value = current;
    }
  });
}

function setSelectDefaults() {
  document.querySelectorAll("select[name='investigatorId']").forEach((select) => {
    select.value = "";
  });
}

function renderEmptyState() {
  elements.sessionView.classList.add("hidden");
  elements.emptyState.classList.remove("hidden");
  state.session = null;
}

async function api(url, init = {}) {
  const response = await fetch(url, {
    headers: {
      "Content-Type": "application/json",
      ...(init.headers || {}),
    },
    ...init,
  });

  if (!response.ok) {
    const payload = await response.json().catch(() => ({ error: response.statusText }));
    toast(payload.error || "Ошибка запроса", true);
    throw new Error(payload.error || "Ошибка запроса");
  }

  return response.json();
}

function valueOf(form, name) {
  return String(new FormData(form).get(name) || "").trim();
}

function numberOf(form, name) {
  return Number.parseInt(valueOf(form, name) || "0", 10) || 0;
}

function metadataSummary(metadata) {
  if (!metadata) {
    return "";
  }

  return Object.entries(metadata)
    .filter(([, value]) => value !== "")
    .map(([key, value]) => `${key}: ${value}`)
    .join(" • ");
}

function actionDescription(action) {
  const parts = [action.details || "", metadataSummary(action.metadata)].filter(Boolean);
  return parts.join(" • ");
}

function prettyStatus(value) {
  const labels = {
    setup: "Подготовка",
    in_progress: "В процессе",
    completed: "Завершена",
  };
  return labels[value] || titleize(value.replaceAll("_", " "));
}

function prettyPhase(value) {
  const labels = {
    upkeep: "Поддержка",
    movement: "Движение",
    arkham_encounters: "Контакты в Аркхэме",
    other_world_encounters: "Контакты в ином мире",
    mythos: "Миф",
  };
  return labels[value] || titleize(value.replaceAll("_", " "));
}

function prettyLocation(value) {
  if (!value) {
    return "не размещен";
  }

  return value;
}

function titleize(value) {
  return value.replace(/\b\w/g, (char) => char.toUpperCase());
}

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll("\"", "&quot;")
    .replaceAll("'", "&#39;");
}

let toastTimer = null;
function toast(message, isError = false) {
  elements.toast.textContent = message;
  elements.toast.classList.remove("hidden");
  elements.toast.style.background = isError ? "rgba(132, 29, 29, 0.94)" : "rgba(31, 31, 27, 0.92)";

  window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => {
    elements.toast.classList.add("hidden");
  }, 2500);
}
