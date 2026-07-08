const state = {
  sessions: [],
  selectedSessionId: null,
  session: null,
  activeTab: "overview",
  autoRefreshTimer: null,
  autoRefreshInFlight: false,
  autoRefreshIntervalMs: 5000,
  sessionRequestToken: 0,
  boardStateFormSyncedSnapshot: null,
  boardStateFormSessionId: null,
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
  phaseGuide: document.getElementById("phase-guide"),
  investigatorCards: document.getElementById("investigator-cards"),
  actionPreview: document.getElementById("action-preview"),
  playSummary: document.getElementById("play-summary"),
  actionLog: document.getElementById("action-log"),
  toast: document.getElementById("toast"),
  autoRefreshStatus: document.getElementById("auto-refresh-status"),
  startSession: document.getElementById("start-session"),
  advancePhase: document.getElementById("advance-phase"),
  createSessionForm: document.getElementById("create-session-form"),
  noteForm: document.getElementById("note-form"),
  moveForm: document.getElementById("move-form"),
  adjustForm: document.getElementById("adjust-form"),
  drawForm: document.getElementById("draw-form"),
  boardStateForm: document.getElementById("board-state-form"),
  refreshSessions: document.getElementById("refresh-sessions"),
  tabs: document.getElementById("session-tabs"),
  sessionMenu: document.getElementById("session-menu"),
  profileModal: document.getElementById("profile-modal"),
  profileForm: document.getElementById("profile-form"),
  actionModal: document.getElementById("action-modal"),
  actionForm: document.getElementById("action-form"),
};

document.addEventListener("DOMContentLoaded", async () => {
  applyHash();
  wireEvents();
  setAutoRefreshStatus("syncing");
  await loadSessions(parsedHash().sessionId);
  scheduleAutoRefresh();
});

window.addEventListener("hashchange", async () => {
  const previousSessionId = state.selectedSessionId;
  applyHash();
  if (state.selectedSessionId && state.selectedSessionId !== previousSessionId) {
    setAutoRefreshStatus("syncing");
    await refreshSelectedSession();
    scheduleAutoRefresh();
    return;
  }

  renderTabs();
  scheduleAutoRefresh();
});

function wireEvents() {
  elements.refreshSessions.addEventListener("click", async () => {
    setAutoRefreshStatus("syncing");
    await loadSessions(state.selectedSessionId);
  });
  elements.sessionList.addEventListener("click", handleSessionListClick);
  elements.investigatorCards.addEventListener("click", handleInvestigatorCardClick);
  elements.actionLog.addEventListener("click", handleActionLogClick);
  elements.actionPreview.addEventListener("click", handleActionLogClick);
  elements.tabs.addEventListener("click", handleTabClick);
  elements.sessionMenu.addEventListener("click", handleSessionMenuClick);
  document.addEventListener("visibilitychange", handleVisibilityChange);
  window.addEventListener("beforeunload", stopAutoRefresh);

  document.querySelectorAll("[data-close-modal]").forEach((button) => {
    button.addEventListener("click", () => closeModal(button.getAttribute("data-close-modal")));
  });

  [elements.profileModal, elements.actionModal].forEach((modal) => {
    modal.addEventListener("click", (event) => {
      if (event.target === modal) {
        closeModal(modal.id);
      }
    });
  });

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
        name: String(form.get("name") || "").trim(),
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

  elements.boardStateForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (!state.selectedSessionId) {
      return;
    }

    state.session = await api(`/api/v1/sessions/${state.selectedSessionId}/table-state`, {
      method: "PUT",
      body: JSON.stringify({
        doom: numberOf(event.currentTarget, "doom"),
        awakened: checkedOf(event.currentTarget, "awakened"),
        terror_level: numberOf(event.currentTarget, "terrorLevel"),
        first_player_investigator_id: valueOf(event.currentTarget, "firstPlayerInvestigatorId"),
      }),
    });

    state.boardStateFormSyncedSnapshot = boardStateSnapshotFromSession(state.session);
    state.boardStateFormSessionId = state.session.id;
    toast("Состояние стола сохранено");
    renderSession();
    await loadSessions(state.selectedSessionId);
  });

  elements.profileForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (!state.selectedSessionId) {
      return;
    }

    const investigatorId = valueOf(event.currentTarget, "investigatorId");
    const payload = {
      name: valueOf(event.currentTarget, "name"),
      role: valueOf(event.currentTarget, "role"),
      passive: valueOf(event.currentTarget, "passive"),
      home_location_id: valueOf(event.currentTarget, "homeLocationId"),
      max_stamina: numberOf(event.currentTarget, "maxStamina"),
      stamina: numberOf(event.currentTarget, "stamina"),
      max_sanity: numberOf(event.currentTarget, "maxSanity"),
      sanity: numberOf(event.currentTarget, "sanity"),
      dollars: numberOf(event.currentTarget, "dollars"),
      clue_tokens: numberOf(event.currentTarget, "clueTokens"),
      focus_points: numberOf(event.currentTarget, "focusPoints"),
      movement_points: numberOf(event.currentTarget, "movementPoints"),
      location_id: valueOf(event.currentTarget, "locationId"),
      delayed: checkedOf(event.currentTarget, "delayed"),
      lost_in_time_and_space: checkedOf(event.currentTarget, "lostInTimeAndSpace"),
    };

    state.session = await api(`/api/v1/sessions/${state.selectedSessionId}/investigators/${investigatorId}/profile`, {
      method: "PUT",
      body: JSON.stringify(payload),
    });

    closeModal("profile-modal");
    toast("Профиль сыщика сохранен");
    renderSession();
    await loadSessions(state.selectedSessionId);
  });

  elements.actionForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (!state.selectedSessionId) {
      return;
    }

    const actionId = valueOf(event.currentTarget, "actionId");
    state.session = await api(`/api/v1/sessions/${state.selectedSessionId}/actions/${actionId}`, {
      method: "PATCH",
      body: JSON.stringify({
        details: valueOf(event.currentTarget, "details"),
      }),
    });

    closeModal("action-modal");
    toast("Запись обновлена");
    renderSession();
    await loadSessions(state.selectedSessionId);
  });
}

async function submitSessionAction(form, url, payload) {
  if (!state.selectedSessionId) {
    return;
  }

  state.session = await api(url, {
    method: "POST",
    body: JSON.stringify(payload),
  });

  form.reset();
  setSelectDefaults();
  toast("Действие сохранено");
  renderSession();
  await loadSessions(state.selectedSessionId);
}

async function loadSessions(preferredSessionId, options = {}) {
  const { refreshSelection = true, suppressErrorToast = false } = options;
  const payload = await api("/api/v1/sessions", { suppressErrorToast });
  const sessions = Array.isArray(payload?.sessions) ? payload.sessions : [];
  state.sessions = sessions;

  const hashState = parsedHash();
  const preferred = preferredSessionId || hashState.sessionId;
  if (preferred && sessions.some((session) => session.id === preferred)) {
    state.selectedSessionId = preferred;
  } else if (!state.selectedSessionId && sessions.length > 0) {
    state.selectedSessionId = sessions[0].id;
  } else if (state.selectedSessionId && !sessions.some((session) => session.id === state.selectedSessionId)) {
    state.selectedSessionId = sessions[0]?.id || null;
  }

  syncHash();
  renderSessionList();

  if (refreshSelection && state.selectedSessionId) {
    await refreshSelectedSession({ suppressErrorToast });
  } else {
    if (!state.selectedSessionId) {
      renderEmptyState();
    }
    updateAutoRefreshIdleState();
  }
}

async function refreshSelectedSession(options = {}) {
  const { suppressErrorToast = false } = options;
  if (!state.selectedSessionId) {
    renderEmptyState();
    return;
  }

  const requestToken = ++state.sessionRequestToken;
  try {
    const session = await api(`/api/v1/sessions/${state.selectedSessionId}`, { suppressErrorToast });
    if (requestToken !== state.sessionRequestToken) {
      return;
    }
    state.session = session;
  } catch (error) {
    if (requestToken !== state.sessionRequestToken) {
      return;
    }
    state.selectedSessionId = null;
    state.session = null;
    await loadSessions(null, { suppressErrorToast });
    return;
  }

  renderSession();
  renderSessionList();
  setAutoRefreshStatus("live");
}

function renderSessionList() {
  if (state.sessions.length === 0) {
    elements.sessionList.innerHTML = `
      <div class="session-empty">
        <strong>Сессий пока нет</strong>
        <p class="muted">Создайте первый стол слева.</p>
      </div>
    `;
    return;
  }

  elements.sessionList.innerHTML = state.sessions
    .map((session) => {
      const isActive = session.id === state.selectedSessionId ? "active" : "";
      const unresolvedCount = session.investigators.filter((investigator) => !investigator.setup_profile_resolved).length;
      const warning = unresolvedCount > 0
        ? `<span class="pill warning">${unresolvedCount} ждут настройки</span>`
        : `<span class="pill ok">готово</span>`;

      return `
        <article class="session-item ${isActive}">
          <button type="button" class="session-select" data-select-session="${escapeHtml(session.id)}">
            <strong>${escapeHtml(session.name || session.id)}</strong>
            <span class="muted small">${escapeHtml(session.id)}</span>
            <span class="muted small">${prettyStatus(session.status)} / ${prettyPhase(session.turn.current_phase)} / Раунд ${session.turn.round}</span>
            <span class="muted small">${escapeHtml(session.ancient_one.name)} / ${escapeHtml(session.investigators.map((investigator) => investigator.name).join(", "))}</span>
          </button>
          <div class="session-item-side">
            ${warning}
            <details class="inline-menu">
              <summary class="menu-button">...</summary>
              <div class="menu-popover">
                <button type="button" data-session-menu-action="rename" data-session-id="${escapeHtml(session.id)}">Переименовать</button>
                <button type="button" data-session-menu-action="delete" data-session-id="${escapeHtml(session.id)}" class="danger-text">Удалить</button>
              </div>
            </details>
          </div>
        </article>
      `;
    })
    .join("");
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
  elements.sessionTitle.textContent = session.name || session.id;
  elements.sessionSubtitle.textContent = `${session.ancient_one.name} / ${session.investigators.length} сыщиков / первый игрок ${firstPlayerName(session)}`;
  elements.currentPhase.textContent = prettyPhase(session.turn.current_phase);
  elements.currentRound.textContent = String(session.turn.round);
  elements.terrorLevel.textContent = String(session.board.terror_level);
  const actionLog = Array.isArray(session.action_log) ? session.action_log : [];
  elements.actionCount.textContent = String(actionLog.length);

  elements.startSession.disabled = session.status !== "setup";
  elements.advancePhase.disabled = session.status !== "in_progress";

  renderTabs();
  renderPhaseGuide(session);
  renderInvestigators(session);
  renderPlaySummary(session);
  renderActionLog(actionLog);
  renderActionPreview(actionLog.slice(0, 4));
  populateInvestigatorSelects(session.investigators);
  populateBoardStateForm(session);
}

function renderTabs() {
  document.querySelectorAll(".tab-panel").forEach((panel) => panel.classList.add("hidden"));
  const currentPanel = document.getElementById(`tab-${state.activeTab}`);
  if (currentPanel) {
    currentPanel.classList.remove("hidden");
  }

  elements.tabs.querySelectorAll("[data-tab]").forEach((button) => {
    button.classList.toggle("active", button.getAttribute("data-tab") === state.activeTab);
  });
}

function renderPhaseGuide(session) {
  const checklist = phaseChecklist(session);
  const reminders = bossReminders(session);

  elements.phaseGuide.innerHTML = `
    <div class="guide-card">
      <strong>${prettyPhase(session.turn.current_phase)}</strong>
      <p class="muted">${session.status === "setup" ? "Завершите подготовку стола перед началом партии." : "Используйте это как быстрый чеклист по фазе, пока игра идет на физическом поле."}</p>
      <div class="stack tight">
        ${checklist.map((item) => `<div class="bullet-line">${escapeHtml(item)}</div>`).join("")}
      </div>
    </div>
    <div class="guide-card highlight">
      <strong>Фокус на Древнем</strong>
      <div class="stack tight">
        ${reminders.map((item) => `<div class="bullet-line">${escapeHtml(item)}</div>`).join("")}
      </div>
    </div>
  `;
}

function renderInvestigators(session) {
  elements.investigatorCards.innerHTML = session.investigators
    .map((investigator) => {
      const reminders = investigatorReminders(session, investigator);
      const setupState = investigator.setup_profile_resolved
        ? `<span class="pill ok">профиль готов</span>`
        : `<span class="pill warning">нужна настройка</span>`;
      const delayed = investigator.delayed ? `<span class="pill warning">задержан</span>` : "";
      const lost = investigator.lost_in_time_and_space ? `<span class="pill warning">потерян</span>` : "";
      const role = investigator.role ? `<span class="muted small">${escapeHtml(investigator.role)}</span>` : "";
      const passive = investigator.passive ? `<p class="passive-box">${escapeHtml(investigator.passive)}</p>` : "";

      return `
        <article class="investigator-card ${investigator.setup_profile_resolved ? "" : "attention"}">
          <div class="card-top">
            <div>
              <h3>${escapeHtml(investigator.name)}</h3>
              ${role}
            </div>
            <button type="button" class="ghost compact" data-edit-investigator="${escapeHtml(investigator.id)}">Профиль</button>
          </div>
          <div class="badge-row">
            ${setupState}
            ${delayed}
            ${lost}
          </div>
          <div class="investigator-meta">
            <span>ID: ${escapeHtml(investigator.id)}</span>
            <span>Локация: ${escapeHtml(prettyLocation(investigator.location_id))}</span>
            <span>Дом: ${escapeHtml(prettyLocation(investigator.home_location_id))}</span>
          </div>
          <div class="resource-row">
            <span>Выносливость ${investigator.stamina}/${investigator.max_stamina || "?"}</span>
            <span>Рассудок ${investigator.sanity}/${investigator.max_sanity || "?"}</span>
          </div>
          <div class="resource-row">
            <span>Доллары ${investigator.dollars}</span>
            <span>Улики ${investigator.clue_tokens}</span>
            <span>Фокус ${investigator.focus_points}</span>
            <span>Передвижение ${investigator.movement_points}</span>
          </div>
          ${passive}
          <div class="reminder-list">
            ${reminders.map((item) => `<div class="reminder-line">${escapeHtml(item)}</div>`).join("")}
          </div>
        </article>
      `;
    })
    .join("");
}

function renderPlaySummary(session) {
  const unresolved = session.investigators.filter((investigator) => !investigator.setup_profile_resolved);
  const summaryItems = [
    `Статус: ${prettyStatus(session.status)}`,
    `Фаза: ${prettyPhase(session.turn.current_phase)}`,
    `Древний: ${session.ancient_one.name}`,
    `Рок: ${session.ancient_one.doom}${session.ancient_one.awakened ? " / пробужден" : ""}`,
    `Уровень ужаса: ${session.board.terror_level}`,
    `Первый игрок: ${firstPlayerName(session)}`,
    `Записей в истории: ${(session.action_log || []).length}`,
  ];

  if (unresolved.length > 0) {
    summaryItems.push(`Профили ждут настройки: ${unresolved.map((investigator) => investigator.name).join(", ")}`);
  } else {
    summaryItems.push("Все профили сыщиков заполнены.");
  }

  elements.playSummary.innerHTML = summaryItems
    .map((item) => `<div class="guide-card"><strong>${escapeHtml(item)}</strong></div>`)
    .join("");
}

function renderActionPreview(actions) {
  if (!actions.length) {
    elements.actionPreview.innerHTML = `
      <div class="action-empty">
        <strong>Свежих записей нет</strong>
        <p class="muted">Здесь появятся последние действия.</p>
      </div>
    `;
    return;
  }

  elements.actionPreview.innerHTML = actions.map(actionMarkup).join("");
}

function renderActionLog(actions) {
  if (!actions.length) {
    elements.actionLog.innerHTML = `
      <div class="action-empty">
        <strong>История пока пуста</strong>
        <p class="muted">Здесь будут перемещения, заметки, карты и смены фаз.</p>
      </div>
    `;
    return;
  }

  elements.actionLog.innerHTML = actions.map(actionMarkup).join("");
}

function actionMarkup(action) {
  return `
    <article class="action-item">
      <div class="action-top">
        <header>
          <strong>${escapeHtml(action.summary)}</strong>
          <span class="action-meta">${prettyPhase(action.phase)} / Раунд ${action.round}</span>
        </header>
        <details class="inline-menu">
          <summary class="menu-button">...</summary>
          <div class="menu-popover">
            <button type="button" data-action-menu-action="edit" data-action-id="${escapeHtml(action.id)}">Изменить заметку</button>
            <button type="button" data-action-menu-action="delete" data-action-id="${escapeHtml(action.id)}" class="danger-text">Удалить</button>
          </div>
        </details>
      </div>
      <div class="action-meta">${escapeHtml(action.investigator_name || "Стол")} / ${new Date(action.created_at).toLocaleString("ru-RU")}</div>
      <p>${escapeHtml(actionDescription(action) || "Без дополнительных комментариев.")}</p>
    </article>
  `;
}

function populateInvestigatorSelects(investigators) {
  const options = [
    `<option value="">Выберите сыщика</option>`,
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

function populateBoardStateForm(session) {
  const firstPlayerSelect = elements.boardStateForm.elements.namedItem("firstPlayerInvestigatorId");
  const nextSnapshot = boardStateSnapshotFromSession(session);
  const currentSelection = firstPlayerSelect.value;
  firstPlayerSelect.innerHTML = session.investigators
    .map((investigator) => `<option value="${escapeHtml(investigator.id)}">${escapeHtml(investigator.name)}</option>`)
    .join("");

  if ([...firstPlayerSelect.options].some((option) => option.value === currentSelection)) {
    firstPlayerSelect.value = currentSelection;
  }

  if (boardStateFormIsDirty() && !boardStateSnapshotsEqual(boardStateSnapshotFromForm(), nextSnapshot)) {
    return;
  }

  firstPlayerSelect.value = nextSnapshot.firstPlayerInvestigatorId;
  elements.boardStateForm.elements.namedItem("doom").value = nextSnapshot.doom;
  elements.boardStateForm.elements.namedItem("terrorLevel").value = nextSnapshot.terrorLevel;
  elements.boardStateForm.elements.namedItem("awakened").checked = nextSnapshot.awakened;
  state.boardStateFormSyncedSnapshot = nextSnapshot;
  state.boardStateFormSessionId = session.id;
}

function setSelectDefaults() {
  document.querySelectorAll("select[name='investigatorId']").forEach((select) => {
    select.value = "";
  });
}

function boardStateSnapshotFromSession(session) {
  return {
    firstPlayerInvestigatorId: session.turn.first_player_investigator_id || session.investigators[0]?.id || "",
    doom: String(session.ancient_one.doom ?? 0),
    terrorLevel: String(session.board.terror_level ?? 0),
    awakened: Boolean(session.ancient_one.awakened),
  };
}

function boardStateSnapshotFromForm() {
  return {
    firstPlayerInvestigatorId: valueOf(elements.boardStateForm, "firstPlayerInvestigatorId"),
    doom: valueOf(elements.boardStateForm, "doom"),
    terrorLevel: valueOf(elements.boardStateForm, "terrorLevel"),
    awakened: checkedOf(elements.boardStateForm, "awakened"),
  };
}

function boardStateSnapshotsEqual(left, right) {
  if (!left || !right) {
    return false;
  }

  return left.firstPlayerInvestigatorId === right.firstPlayerInvestigatorId
    && left.doom === right.doom
    && left.terrorLevel === right.terrorLevel
    && left.awakened === right.awakened;
}

function boardStateFormIsDirty() {
  if (!state.boardStateFormSyncedSnapshot || state.boardStateFormSessionId !== state.selectedSessionId) {
    return false;
  }

  return !boardStateSnapshotsEqual(boardStateSnapshotFromForm(), state.boardStateFormSyncedSnapshot);
}

function renderEmptyState() {
  elements.sessionView.classList.add("hidden");
  elements.emptyState.classList.remove("hidden");
  state.session = null;
  state.boardStateFormSyncedSnapshot = null;
  state.boardStateFormSessionId = null;
  updateAutoRefreshIdleState();
}

function scheduleAutoRefresh(delay = state.autoRefreshIntervalMs) {
  stopAutoRefresh();
  if (document.hidden) {
    updateAutoRefreshIdleState();
    return;
  }

  state.autoRefreshTimer = window.setTimeout(() => {
    void performAutoRefresh();
  }, delay);
}

function stopAutoRefresh() {
  if (state.autoRefreshTimer) {
    window.clearTimeout(state.autoRefreshTimer);
    state.autoRefreshTimer = null;
  }
}

async function performAutoRefresh() {
  if (document.hidden) {
    updateAutoRefreshIdleState();
    scheduleAutoRefresh();
    return;
  }

  if (state.autoRefreshInFlight) {
    scheduleAutoRefresh();
    return;
  }

  state.autoRefreshInFlight = true;
  setAutoRefreshStatus("syncing");

  try {
    await loadSessions(state.selectedSessionId, {
      refreshSelection: false,
      suppressErrorToast: true,
    });
    if (state.selectedSessionId) {
      await refreshSelectedSession({ suppressErrorToast: true });
    } else {
      updateAutoRefreshIdleState();
    }
  } catch (error) {
    console.error("Auto refresh failed", error);
    setAutoRefreshStatus("error");
  } finally {
    state.autoRefreshInFlight = false;
    scheduleAutoRefresh();
  }
}

function handleVisibilityChange() {
  if (document.hidden) {
    stopAutoRefresh();
    updateAutoRefreshIdleState();
    return;
  }

  void performAutoRefresh();
}

function handleTabClick(event) {
  const button = event.target.closest("[data-tab]");
  if (!button) {
    return;
  }

  state.activeTab = button.getAttribute("data-tab");
  syncHash();
  renderTabs();
}

async function handleSessionListClick(event) {
  const selectButton = event.target.closest("[data-select-session]");
  if (selectButton) {
    state.selectedSessionId = selectButton.getAttribute("data-select-session");
    syncHash();
    setAutoRefreshStatus("syncing");
    await refreshSelectedSession();
    scheduleAutoRefresh();
    return;
  }

  const actionButton = event.target.closest("[data-session-menu-action]");
  if (actionButton) {
    await runSessionAction(
      actionButton.getAttribute("data-session-id"),
      actionButton.getAttribute("data-session-menu-action"),
    );
  }
}

async function handleSessionMenuClick(event) {
  const actionButton = event.target.closest("[data-session-action]");
  if (!actionButton || !state.selectedSessionId) {
    return;
  }

  await runSessionAction(state.selectedSessionId, actionButton.getAttribute("data-session-action"));
}

function handleInvestigatorCardClick(event) {
  const button = event.target.closest("[data-edit-investigator]");
  if (!button || !state.session) {
    return;
  }

  openProfileEditor(button.getAttribute("data-edit-investigator"));
}

async function handleActionLogClick(event) {
  const actionButton = event.target.closest("[data-action-menu-action]");
  if (!actionButton || !state.session) {
    return;
  }

  const actionID = actionButton.getAttribute("data-action-id");
  const kind = actionButton.getAttribute("data-action-menu-action");
  if (kind === "edit") {
    openActionEditor(actionID);
    return;
  }

  if (kind === "delete") {
      const confirmed = window.confirm("Удалить эту запись? Текущее состояние сессии останется без изменений.");
    if (!confirmed) {
      return;
    }

    state.session = await api(`/api/v1/sessions/${state.selectedSessionId}/actions/${actionID}`, {
      method: "DELETE",
    });
    toast("Запись удалена");
    renderSession();
    await loadSessions(state.selectedSessionId);
  }
}

async function runSessionAction(sessionID, action) {
  if (!sessionID) {
    return;
  }

  if (action === "rename") {
    const current = state.sessions.find((session) => session.id === sessionID) || state.session;
    const nextName = window.prompt("Новое название сессии", current?.name || current?.id || "");
    if (nextName === null) {
      return;
    }

    const updated = await api(`/api/v1/sessions/${sessionID}`, {
      method: "PATCH",
      body: JSON.stringify({ name: nextName }),
    });
    if (state.selectedSessionId === sessionID) {
      state.session = updated;
      renderSession();
    }
    toast("Сессия переименована");
    await loadSessions(sessionID);
    return;
  }

  if (action === "clear-history") {
    const confirmed = window.confirm("Очистить историю? Текущее состояние поля сохранится.");
    if (!confirmed) {
      return;
    }

    await api(`/api/v1/sessions/${sessionID}/history/clear`, { method: "POST" });
    toast("История очищена");
    await refreshSelectedSession();
    await loadSessions(sessionID);
    return;
  }

  if (action === "delete") {
    const confirmed = window.confirm("Удалить эту сессию навсегда?");
    if (!confirmed) {
      return;
    }

    await api(`/api/v1/sessions/${sessionID}`, { method: "DELETE" });
    if (state.selectedSessionId === sessionID) {
      state.selectedSessionId = null;
      state.session = null;
    }
    toast("Сессия удалена");
    await loadSessions(null);
  }
}

function openProfileEditor(investigatorID) {
  const investigator = state.session?.investigators?.find((item) => item.id === investigatorID);
  if (!investigator) {
    return;
  }

  setField(elements.profileForm, "investigatorId", investigator.id);
  setField(elements.profileForm, "name", investigator.name);
  setField(elements.profileForm, "role", investigator.role || "");
  setField(elements.profileForm, "passive", investigator.passive || "");
  setField(elements.profileForm, "homeLocationId", investigator.home_location_id || "");
  setField(elements.profileForm, "maxStamina", investigator.max_stamina || 0);
  setField(elements.profileForm, "stamina", investigator.stamina || 0);
  setField(elements.profileForm, "maxSanity", investigator.max_sanity || 0);
  setField(elements.profileForm, "sanity", investigator.sanity || 0);
  setField(elements.profileForm, "dollars", investigator.dollars || 0);
  setField(elements.profileForm, "clueTokens", investigator.clue_tokens || 0);
  setField(elements.profileForm, "focusPoints", investigator.focus_points || 0);
  setField(elements.profileForm, "movementPoints", investigator.movement_points || 0);
  setField(elements.profileForm, "locationId", investigator.location_id === "setup-pending" ? "" : investigator.location_id || "");
  setChecked(elements.profileForm, "delayed", Boolean(investigator.delayed));
  setChecked(elements.profileForm, "lostInTimeAndSpace", Boolean(investigator.lost_in_time_and_space));
  openModal("profile-modal");
}

function openActionEditor(actionID) {
  const action = state.session?.action_log?.find((item) => item.id === actionID);
  if (!action) {
    return;
  }

  setField(elements.actionForm, "actionId", action.id);
  setField(elements.actionForm, "details", action.details || "");
  openModal("action-modal");
}

function openModal(id) {
  document.getElementById(id)?.classList.remove("hidden");
}

function closeModal(id) {
  document.getElementById(id)?.classList.add("hidden");
}

function phaseChecklist(session) {
  if (session.status === "setup") {
    return [
      "Заполните профиль каждого сыщика точными стартовыми значениями, без временных заглушек.",
      "Укажите домашние локации, текущие позиции и стартовые ресурсы на столе.",
      "Проверьте первого игрока и начинайте только когда физическое поле совпадает с трекером.",
    ];
  }

  const phase = session.turn.current_phase;
  if (phase === "upkeep") {
    return [
      "Обновите очки движения на раунд и разберите эффекты подготовки.",
      "Сдвиньте ползунки, восстановите задержанных сыщиков и подготовьте нужные карты.",
      "Проверьте жалование, банковские займы, благословения, проклятия и все эффекты этой фазы.",
    ];
  }

  if (phase === "movement") {
    return [
      "Потратьте очки движения, разберите блокировки на улицах и отметьте конечные локации.",
      "Не забудьте: задержанные сыщики встают, а не двигаются как обычно.",
      "Обновляйте перемещения здесь, чтобы фаза контактов началась из правильных точек.",
    ];
  }

  if (phase === "arkham_encounters") {
    return [
      "Разберите контакты сыщиков в Аркхэме, если они не вошли во врата.",
      "Проверьте получение улик, нестабильные локации и попытки закрыть или запечатать врата.",
      "Важные итоги для следующего раунда заносите в заметки.",
    ];
  }

  if (phase === "other_world_encounters") {
    return [
      "Разберите контакты в Иных мирах для всех сыщиков за пределами Аркхэма.",
      "Проверьте, возвращается ли кто-то через исследованные врата после этой фазы.",
      "Запишите изменения рассудка и выносливости перед переходом к Мифу.",
    ];
  }

  return [
    "Разберите карту Мифа по порядку: врата, улика, монстры, затем текст карты.",
    "Примените глобальные эффекты Древнего и продвижение слухов до конца раунда.",
    "Запишите итог Мифа в лог, чтобы потом было легко восстановить ход партии.",
  ];
}

function bossReminders(session) {
  const reminders = [
    `${session.ancient_one.name}: проверьте карту или памятку Древнего на постоянный эффект во время фазы "${prettyPhase(session.turn.current_phase)}".`,
  ];

  if (session.ancient_one.awakened) {
    reminders.push("Древний пробудился, значит стол уже должен быть в режиме финальной битвы.");
  } else {
    reminders.push(`Текущий рок: ${session.ancient_one.doom}. Держите его синхронным с физическим полем через блок "Состояние стола".`);
  }

  if (session.turn.current_phase === "mythos") {
    reminders.push("Именно эта фаза чаще всего меняет рок, движение монстров и глобальные условия.");
  }

  return reminders;
}

function investigatorReminders(session, investigator) {
  const reminders = [];
  if (!investigator.setup_profile_resolved) {
    reminders.push("Заполните стартовый профиль: дом, текущую локацию, максимумы характеристик и стартовые ресурсы.");
  }

  if (investigator.passive) {
    reminders.push(`Пассивная способность: ${investigator.passive}`);
  }

  if (investigator.home_location_id) {
    reminders.push(`Домашняя локация: ${prettyLocation(investigator.home_location_id)}.`);
  }

  if (investigator.delayed) {
    reminders.push("Задержан: этот сыщик встает, а не выполняет обычное движение.");
  }

  if (investigator.lost_in_time_and_space) {
    reminders.push("Потерян во времени и пространстве: убедитесь, что сыщик пропускает обычный цикл поля до возвращения.");
  }

  if (session.status === "setup") {
    reminders.push("Перед стартом убедитесь, что физическое поле и эта карточка показывают одно и то же стартовое состояние.");
  } else if (session.turn.current_phase === "movement") {
    reminders.push(`Фаза движения: отслеживайте маршрут из точки "${prettyLocation(investigator.location_id)}" и обновите конечную остановку.`);
  } else if (session.turn.current_phase === "arkham_encounters") {
    reminders.push("Фаза контактов в Аркхэме: разыграйте текущую локацию, если врата не меняют ситуацию.");
  } else if (session.turn.current_phase === "other_world_encounters") {
    reminders.push("Фаза Иных миров: подтвердите, что сыщик находится за пределами Аркхэма, прежде чем что-то разыгрывать.");
  } else if (session.turn.current_phase === "mythos") {
    reminders.push(`Проверка Мифа: убедитесь, влияет ли ${session.ancient_one.name} или карта Мифа на этого сыщика напрямую.`);
  } else {
    reminders.push("Подготовка: приведите эффекты в готовность, сдвиньте ползунки и проверьте ресурсы начала раунда.");
  }

  return reminders;
}

function actionDescription(action) {
  const parts = [];
  const metadata = action.metadata || {};

  if (action.type === "investigator_moved" && metadata.location_id) {
    parts.push(`Локация: ${prettyLocation(metadata.location_id)}`);
  } else if (action.type === "investigator_adjusted") {
    const deltas = [
      formatDelta("stamina", metadata.stamina_delta),
      formatDelta("sanity", metadata.sanity_delta),
      formatDelta("dollars", metadata.dollars_delta),
      formatDelta("clues", metadata.clue_tokens_delta),
      formatDelta("focus", metadata.focus_points_delta),
      formatDelta("movement", metadata.movement_points_delta),
    ].filter(Boolean);
    if (deltas.length > 0) {
      parts.push(deltas.join(", "));
    }
  } else if (action.type === "card_drawn") {
    const drawBits = [];
    if (metadata.deck) {
      drawBits.push(`Колода: ${metadata.deck}`);
    }
    if (metadata.card_name) {
      drawBits.push(`Карта: ${metadata.card_name}`);
    }
    if (drawBits.length > 0) {
      parts.push(drawBits.join(" / "));
    }
  } else if (action.type === "table_state_updated") {
    const stateBits = [];
    if (metadata.doom !== undefined) {
      stateBits.push(`Рок: ${metadata.doom}`);
    }
    if (metadata.terror_level !== undefined) {
      stateBits.push(`Ужас: ${metadata.terror_level}`);
    }
    if (metadata.first_player_name) {
      stateBits.push(`Первый игрок: ${metadata.first_player_name}`);
    }
    if (metadata.awakened === "true") {
      stateBits.push("Древний пробудился");
    }
    if (stateBits.length > 0) {
      parts.push(stateBits.join(" / "));
    }
  }

  if (action.details) {
    parts.push(action.details);
  }

  return parts.join(" / ");
}

function formatDelta(label, value) {
  if (value === undefined || value === null || value === "" || Number(value) === 0) {
    return "";
  }

  const labels = {
    stamina: "Выносливость",
    sanity: "Рассудок",
    dollars: "Доллары",
    clues: "Улики",
    focus: "Фокус",
    movement: "Движение",
  };
  const number = Number(value);
  const sign = number > 0 ? "+" : "";
  return `${labels[label] || label} ${sign}${number}`;
}

async function api(url, init = {}) {
  const { suppressErrorToast = false, ...requestInit } = init;
  const response = await fetch(url, {
    headers: {
      "Content-Type": "application/json",
      ...(requestInit.headers || {}),
    },
    ...requestInit,
  });

  if (!response.ok) {
    const payload = await response.json().catch(() => ({ error: response.statusText }));
    if (!suppressErrorToast) {
      toast(payload.error || "Ошибка запроса", true);
    }
    throw new Error(payload.error || "Ошибка запроса");
  }

  if (response.status === 204) {
    return null;
  }

  return response.json();
}

function parsedHash() {
  const params = new URLSearchParams(window.location.hash.replace(/^#/, ""));
  return {
    sessionId: params.get("session"),
    tab: params.get("tab") || "overview",
  };
}

function applyHash() {
  const hashState = parsedHash();
  state.selectedSessionId = hashState.sessionId || state.selectedSessionId;
  state.activeTab = ["overview", "play", "history"].includes(hashState.tab) ? hashState.tab : "overview";
}

function syncHash() {
  const params = new URLSearchParams();
  if (state.selectedSessionId) {
    params.set("session", state.selectedSessionId);
  }
  if (state.activeTab !== "overview") {
    params.set("tab", state.activeTab);
  }

  const nextHash = params.toString();
  if (window.location.hash.replace(/^#/, "") !== nextHash) {
    history.replaceState(null, "", nextHash ? `#${nextHash}` : window.location.pathname);
  }
}

function valueOf(form, name) {
  return String(new FormData(form).get(name) || "").trim();
}

function numberOf(form, name) {
  return Number.parseInt(valueOf(form, name) || "0", 10) || 0;
}

function checkedOf(form, name) {
  return Boolean(form.elements.namedItem(name)?.checked);
}

function setField(form, name, value) {
  const field = form.elements.namedItem(name);
  if (field) {
    field.value = value;
  }
}

function setChecked(form, name, value) {
  const field = form.elements.namedItem(name);
  if (field) {
    field.checked = value;
  }
}

function firstPlayerName(session) {
  const first = session.investigators.find((investigator) => investigator.id === session.turn.first_player_investigator_id);
  return first?.name || session.investigators[0]?.name || "неизвестно";
}

function prettyStatus(value) {
  const labels = {
    setup: "Подготовка",
    in_progress: "В процессе",
    completed: "Завершена",
  };
  return labels[value] || titleize(String(value).replaceAll("_", " "));
}

function prettyPhase(value) {
  const labels = {
    upkeep: "Подготовка",
    movement: "Движение",
    arkham_encounters: "Контакты в Аркхэме",
    other_world_encounters: "Контакты в Иных мирах",
    mythos: "Миф",
  };
  return labels[value] || titleize(String(value).replaceAll("_", " "));
}

function prettyLocation(value) {
  if (!value || value === "setup-pending") {
    return "не указано";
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
  elements.toast.classList.toggle("error", isError);

  window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => {
    elements.toast.classList.add("hidden");
  }, 2600);
}

function setAutoRefreshStatus(mode) {
  if (!elements.autoRefreshStatus) {
    return;
  }

  elements.autoRefreshStatus.classList.remove("live", "syncing", "error");
  const labels = {
    idle: state.selectedSessionId ? "Ожидание обновления..." : "Выберите сессию",
    syncing: "Синхронизация...",
    live: `Синхронизировано ${new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" })}`,
    error: "Ошибка синхронизации",
  };

  if (mode !== "idle") {
    elements.autoRefreshStatus.classList.add(mode);
  }
  elements.autoRefreshStatus.textContent = labels[mode] || labels.idle;
}

function updateAutoRefreshIdleState() {
  if (state.autoRefreshInFlight) {
    return;
  }

  setAutoRefreshStatus("idle");
}
