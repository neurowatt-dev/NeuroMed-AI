const EXTENSIONS = {
  computerUse: { path: "/v1/config/computer_use", title: "title_computer_use", prefix: "computer" },
  ghidra: { path: "/v1/config/ghidra", title: "title_app_decompiler", prefix: "ghidra" },
};

const extensionTimers = {};

async function extensionConfig(name) {
  try {
    const response = await fetch(`${API}${EXTENSIONS[name].path}`);
    if (response.ok) {
      return (await response.json()) || {};
    }
  } catch (err) {
    console.error("extensionConfig", name, err);
  }
  return {};
}

function extensionFields(name, detail) {
  const prefix = EXTENSIONS[name].prefix;
  return {
    [name]: flag(detail.enabled === true),
    [`${prefix}Supported`]: detail.supported === true,
    [`${prefix}Busy`]: detail.busy === true,
    [`${prefix}Failed`]: detail.busy !== true && Boolean(detail.error),
  };
}

async function extensionData() {
  const names = Object.keys(EXTENSIONS);
  const details = await Promise.all(names.map(extensionConfig));
  names.forEach((name, i) => {
    if (details[i].busy === true) {
      watchExtension(name);
    }
  });
  return Object.assign(
    { extensionShow: details.some((detail) => detail.supported === true) },
    ...names.map((name, i) => extensionFields(name, details[i])),
  );
}

function watchExtension(name) {
  if (!extensionTimers[name]) {
    extensionTimers[name] = setTimeout(() => pollExtension(name), 1000);
  }
}

async function pollExtension(name) {
  extensionTimers[name] = 0;
  const detail = await extensionConfig(name);
  if (detail.supported === undefined) {
    watchExtension(name);
    return;
  }
  Object.assign(pageApp.data, extensionFields(name, detail));
  renderExtensionPopup(name, detail);
  if (detail.busy === true) {
    watchExtension(name);
  }
}

function extensionStatusText(detail) {
  const elapsed = `${Math.floor(detail.elapsed / 60)}:${String(detail.elapsed % 60).padStart(2, "0")}`;
  if (detail.busy) {
    const step = { download: "label_downloading", install: "label_installing", connect: "label_connecting" }[detail.step];
    return [i18n(step || "label_computer_use_busy"), detail.detail, elapsed].filter(Boolean).join(" · ");
  }
  if (detail.error) {
    return `${i18n("text_failed")} · ${detail.error}`;
  }
  return detail.enabled ? `${i18n("text_enabled")} · ${elapsed}` : i18n("text_disabled");
}

function renderExtensionPopup(name, detail) {
  const root = $("#extension-popup");
  if (!root || root.dataset.name !== name) {
    return;
  }
  const status = root.querySelector("p.status");
  status.textContent = extensionStatusText(detail);
  status.classList.toggle("error", !detail.busy && Boolean(detail.error));
  root.querySelector("p.background").hidden = detail.busy !== true;
  const grant = root.querySelector("p.grant");
  grant.hidden = detail.busy === true || Boolean(detail.error) || !detail.grant_command;
  grant.textContent = grant.hidden ? "" : i18n("hint_computer_use_grant", detail.grant_command);
  root.querySelector("pre.log").textContent = (detail.lines || []).join("\n");
}

async function openExtensionPopup(name) {
  $("#extension-popup")?.remove();

  const close = _("button", { type: "button" }, i18n("text_close"));
  const root = _("div.popup", [
    _("div.panel", [
      _("strong", i18n(EXTENSIONS[name].title)),
      _("p.status", i18n("label_computer_use_busy")),
      _("p.grant"),
      _("pre.log"),
      _("p.background", i18n("hint_install_background")),
      _("footer", [close]),
    ]),
  ]);
  root.id = "extension-popup";
  root.dataset.name = name;

  close.addEventListener("click", () => root.remove());
  root.addEventListener("click", (e) => {
    if (e.target === root) root.remove();
  });
  document.body.appendChild(root);
  clearTimeout(extensionTimers[name]);
  await pollExtension(name);
}

async function enableExtension(name, password) {
  try {
    const response = await fetch(`${API}${EXTENSIONS[name].path}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ enable: true, password: password }),
    });
    if (response.ok) {
      $("#extension-password-popup")?.remove();
      openExtensionPopup(name);
      return;
    }
    const detail = await response.json().catch(() => ({}));
    if (detail.need_password) {
      openExtensionPassword(name, password ? detail.error : "");
      return;
    }
    alert(detail.error || `HTTP ${response.status}`);
  } catch (err) {
    console.error("enableExtension", name, err);
    alert(err.message || i18n("text_failed"));
  }
}

function openExtensionPassword(name, error) {
  $("#extension-password-popup")?.remove();

  const field = _("input", {
    type: "password",
    autocomplete: "off",
    "data-1p-ignore": "true",
    "data-lpignore": "true",
    placeholder: i18n("label_password"),
  });
  const status = _("p.status.error", error);
  status.hidden = !error;
  const cancel = _("button", { type: "button" }, i18n("text_cancel"));
  const enable = _("button.submit", { type: "button" }, i18n("text_enable"));
  const root = _("div.popup", [
    _("div.panel", [
      _("strong", i18n(EXTENSIONS[name].title)),
      _("p", i18n("hint_homebrew_password")),
      field,
      status,
      _("footer", [cancel, enable]),
    ]),
  ]);
  root.id = "extension-password-popup";

  const close = () => {
    root.remove();
    syncSystemSelects();
  };
  const submit = async () => {
    if (enable.disabled) {
      return;
    }
    if (field.value === "") {
      status.textContent = i18n("label_password_empty");
      status.hidden = false;
      field.focus();
      return;
    }
    enable.disabled = true;
    await enableExtension(name, field.value);
    enable.disabled = false;
    refreshSystem();
  };
  cancel.addEventListener("click", close);
  enable.addEventListener("click", submit);
  field.addEventListener("keydown", (e) => {
    if (e.key === "Enter" && !e.isComposing) {
      e.preventDefault();
      submit();
    }
  });
  root.addEventListener("click", (e) => {
    if (e.target === root) close();
  });

  document.body.appendChild(root);
  field.focus();
}
