(function () {
  "use strict";

  const MAX_BYTES = 10 * 1024 * 1024;
  const EXPIRE_KEY = "pastebin-expire";
  const RECENT_KEY = "pastebin-recent";
  const RECENT_MAX = 30;

  const $ = (id) => document.getElementById(id);
  const form = $("pasteForm");
  const textarea = $("content");
  const gutter = $("lineGutter");
  const syntax = $("syntax");
  const submitBtn = $("submitBtn");
  const editorBody = document.querySelector(".editor-body");

  let created = null; // the link currently shown in the result panel
  let gutterLines = 1;
  let busy = false;

  /* ---------- editor ---------- */

  function updateEditor() {
    const text = textarea.value;
    const lines = countLines(text);
    if (lines !== gutterLines) {
      gutter.textContent = lineNumbers(lines);
      gutterLines = lines;
    }
    gutter.scrollTop = textarea.scrollTop;
    $("stats").textContent = formatStats(text);
    $("clearBtn").hidden = !text;
    submitBtn.disabled = busy;
  }

  function setContent(text, lang) {
    textarea.value = text;
    if (lang) {
      syntax.value = lang;
      syntax.dispatchEvent(new Event("change"));
    }
    textarea.scrollTop = 0;
    updateEditor();
    updateOptions();
  }

  const extensions = { yml: "yaml", mjs: "javascript", htm: "html", cfg: "ini", patch: "diff", bash: "bash", zsh: "bash", log: "text" };
  for (const o of syntax.options) if (o.dataset.ext) extensions[o.dataset.ext] = o.value;

  async function loadFile(file) {
    if (!file) return;
    if (file.size > MAX_BYTES) return showToast(t("toast.tooLarge"));
    const text = await file.text();
    if (text.includes("\0")) return showToast(t("toast.binary"));
    const name = file.name.toLowerCase();
    const lang = name.startsWith("dockerfile") ? "docker" : extensions[name.split(".").pop()];
    setContent(text, lang || "auto");
  }

  textarea.addEventListener("input", updateEditor);
  textarea.addEventListener("scroll", () => { gutter.scrollTop = textarea.scrollTop; });
  $("clearBtn").addEventListener("click", () => { setContent("", "auto"); textarea.focus(); });
  $("openBtn").addEventListener("click", () => $("fileInput").click());
  $("fileInput").addEventListener("change", (e) => {
    loadFile(e.target.files[0]);
    e.target.value = "";
  });

  let dragDepth = 0;
  const hasFiles = (e) => e.dataTransfer && e.dataTransfer.types.includes("Files");
  const setDragging = (on) => editorBody.classList.toggle("dragging", on);
  addEventListener("dragenter", (e) => { if (hasFiles(e)) { dragDepth++; setDragging(true); } });
  addEventListener("dragleave", (e) => { if (hasFiles(e) && --dragDepth <= 0) { dragDepth = 0; setDragging(false); } });
  addEventListener("dragover", (e) => { if (hasFiles(e)) e.preventDefault(); });
  addEventListener("drop", (e) => {
    if (!hasFiles(e)) return;
    e.preventDefault();
    dragDepth = 0;
    setDragging(false);
    loadFile(e.dataTransfer.files[0]);
  });

  addEventListener("keydown", (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key === "Enter" && !submitBtn.disabled && !$("optionsPanel").hidden) {
      e.preventDefault();
      form.requestSubmit(submitBtn);
    }
  });

  /* ---------- format detection ---------- */

  function detectSyntax(full) {
    const s = full.slice(0, 20000);
    const head = s.trimStart();
    if (s.includes("\x1b[")) return "bash";
    if (/^[[{]/.test(head) && full.length < 2e6) {
      try { JSON.parse(full); return "json"; } catch { /* not JSON */ }
    }
    if (/^#!.*python/.test(head)) return "python";
    if (/^#!.*sh\b/.test(head)) return "bash";
    if (/^<\?php/.test(head)) return "php";
    if (/^<(!doctype|html|\?xml|[a-z][\w-]*[\s>])/i.test(head)) return "html";
    if (/^diff --git |^--- .+\n\+\+\+ /m.test(s)) return "diff";
    if (/^FROM \S+/m.test(s) && /^(RUN|CMD|COPY|ENTRYPOINT|WORKDIR) /m.test(s)) return "docker";
    if (/^package \w+\s*$/m.test(s)) return "go";
    if (/^\s*(server|upstream \S+|location [^{]+)\s*\{/m.test(s)) return "nginx";
    if (/^\s*(def \w+\(.*|class \w+.*):\s*$|^from [\w.]+ import |^import [\w.]+\s*$/m.test(s)) return "python";
    if (/^(\s*--.*\n)*\s*(select\s[\s\S]+?\sfrom|insert into|update \S+ set|delete from|create (table|database|index|view|user)|alter table|drop table|grant \w+)\b/i.test(s)) return "sql";
    if (/^\s*\[[\w .:-]+\]\s*$/m.test(s) && /^\s*[\w.-]+\s*=/m.test(s)) return "ini";
    if (/^\s*(const|let|var) [\w{[].*=|=>\s*[{(]|^\s*(async )?function\b.*\{/m.test(s)) return "javascript";
    if (/^\s*(\$ |sudo |apt |dnf |cd |export |echo |docker |kubectl |git |curl |ssh |systemctl )|\b(fi|done|esac)\s*$/m.test(s)) return "bash";
    const lines = s.split("\n").filter((l) => l.trim() && !/^\s*#/.test(l));
    const yaml = lines.filter((l) => /^\s*(- )?[\w./-]+:(\s|$)|^\s*- |^---$/.test(l)).length;
    if (lines.length > 1 && yaml / lines.length > 0.8) return "yaml";
    return "text";
  }

  /* ---------- options ---------- */

  const selectedExpire = () => form.elements.expire.value;

  function updateOptions() {
    const expire = selectedExpire();
    $("expireHint").textContent = t(expire === "burn" ? "expire.hintBurn" : "expire.hint");
    const query = (syntax.value === "auto" ? "" : `lang=${syntax.value}&`) + `expire=${expire}`;
    $("cliExample").textContent = t("cli.example", { query });
  }

  // Burn is never remembered: it should always be a deliberate choice.
  const savedExpire = localStorage.getItem(EXPIRE_KEY);
  document.querySelectorAll('input[name="expire"]').forEach((input) => {
    if (input.value === savedExpire) input.checked = true;
    input.addEventListener("change", () => {
      if (input.value !== "burn") localStorage.setItem(EXPIRE_KEY, input.value);
      updateOptions();
    });
  });
  syntax.addEventListener("change", updateOptions);

  /* ---------- create ---------- */

  function updateResult() {
    if (!created) return;
    $("resultTitle").textContent = t(created.copied ? "result.copied" : "result.title");
    $("resultText").textContent = t(`result.${created.expire}`);
    $("resultPanel").classList.toggle("result--burn", created.expire === "burn");
    const message = t(created.expire === "burn" ? "share.burn" : "share.text", { url: created.url });
    $("whatsappLink").href = `https://wa.me/?text=${encodeURIComponent(message)}`;
    $("emailLink").href =
      `mailto:?subject=${encodeURIComponent(t("share.subject"))}&body=${encodeURIComponent(message)}`;
  }

  function showResult(show) {
    $("resultPanel").hidden = !show;
    $("optionsPanel").hidden = show;
  }

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const content = textarea.value;
    if (busy) return;
    if (!content.trim()) {
      showToast(t("toast.empty"));
      textarea.focus();
      return;
    }
    if (new Blob([content]).size > MAX_BYTES) return showToast(t("toast.tooLarge"));

    const expire = selectedExpire();
    const lang = syntax.value === "auto" ? detectSyntax(content) : syntax.value;
    busy = true;
    submitBtn.disabled = true;
    $("submitText").textContent = t("btn.creating");

    try {
      const res = await fetch(`/paste?lang=${lang}&expire=${expire}`, { method: "POST", body: content });
      if (!res.ok) {
        showToast(t(res.status === 413 ? "toast.tooLarge" : "toast.error"));
        return;
      }
      const url = await res.text();
      created = { url, expire, copied: await copyText(url) };

      $("pasteUrl").value = url;
      $("openLink").href = url;
      $("openLink").hidden = expire === "burn";
      $("curlCommand").textContent = `curl ${url}`; // terminals always get the plain text
      updateResult();
      showResult(true);
      $("resultPanel").focus({ preventScroll: true });
      $("resultPanel").scrollIntoView({ block: "nearest" });

      saveRecent([{
        url, lang, expire,
        expires: res.headers.get("X-Paste-Expires"),
        token: res.headers.get("X-Paste-Delete-Token"),
      }, ...loadRecent()]);
      renderRecent();
    } catch {
      showToast(t("toast.error"));
    } finally {
      busy = false;
      $("submitText").textContent = t("btn.create");
      updateEditor();
    }
  });

  $("copyBtn").addEventListener("click", () => copyWithToast($("pasteUrl").value));
  $("pasteUrl").addEventListener("focus", (e) => e.target.select());
  if (navigator.share) {
    $("shareBtn").hidden = false;
    $("shareBtn").addEventListener("click", () => {
      navigator.share({ url: $("pasteUrl").value }).catch(() => {});
    });
  }
  document.querySelectorAll("[data-copy]").forEach((el) => {
    el.addEventListener("click", () => copyWithToast(el.textContent));
  });
  $("newBtn").addEventListener("click", () => {
    created = null;
    showResult(false);
    setContent("", "auto");
    textarea.focus();
  });

  /* ---------- recent links (this browser only, never the content) ---------- */

  function loadRecent() {
    try {
      const list = JSON.parse(localStorage.getItem(RECENT_KEY)) || [];
      return list.filter((p) => new Date(p.expires) > Date.now());
    } catch {
      return [];
    }
  }

  function saveRecent(list) {
    try {
      localStorage.setItem(RECENT_KEY, JSON.stringify(list.slice(0, RECENT_MAX)));
    } catch { /* storage full or disabled: the list is optional */ }
  }

  function patchRecent(url, patch) {
    saveRecent(loadRecent().flatMap((p) => (p.url !== url ? [p] : patch ? [{ ...p, ...patch }] : [])));
    renderRecent();
  }

  function button(label, className, onClick) {
    const b = document.createElement("button");
    b.type = "button";
    b.className = className;
    b.textContent = label;
    b.addEventListener("click", onClick);
    return b;
  }

  async function removePaste(paste) {
    try {
      const res = await fetch(new URL(paste.url).pathname, {
        method: "DELETE",
        headers: { "X-Paste-Delete-Token": paste.token || "" },
      });
      if (!res.ok && res.status !== 404) throw new Error(res.status);
      patchRecent(paste.url, null);
      showToast(t("toast.deleted"));
    } catch {
      showToast(t("toast.deleteFailed"));
    }
  }

  function recentItem(paste) {
    const li = document.createElement("li");
    const id = new URL(paste.url).pathname.slice(1);
    const burn = paste.expire === "burn";

    const info = document.createElement("div");
    info.className = "recent-info";
    // Opening a burn link from here would tempt its author into burning it.
    const name = document.createElement(burn ? "span" : "a");
    if (!burn) name.href = paste.url;
    name.className = "recent-id";
    name.textContent = id;
    const status = document.createElement("small");
    status.textContent = paste.read ? t("recent.read")
      : burn ? t("recent.unread")
      : t("view.expires", { when: relativeTime(new Date(paste.expires)) });
    if (burn) status.className = paste.read ? "is-read" : "is-burn";
    info.append(name, status);
    li.append(info);

    if (paste.read) {
      li.append(button(t("btn.dismiss"), "link-btn", () => patchRecent(paste.url, null)));
      return li;
    }
    li.append(button(t("btn.copyShort"), "link-btn", () => copyWithToast(paste.url)));
    const del = button(t("btn.delete"), "link-btn link-btn--danger", () => {
      if (del.dataset.armed) return removePaste(paste);
      del.dataset.armed = "1";
      del.textContent = t("btn.confirm");
      setTimeout(() => { delete del.dataset.armed; del.textContent = t("btn.delete"); }, 3000);
    });
    li.append(del);
    return li;
  }

  function renderRecent() {
    const list = loadRecent();
    $("recentPanel").hidden = !list.length;
    $("recentList").replaceChildren(...list.map(recentItem));
  }

  // A HEAD request never burns a paste, so it can tell whether it was read.
  async function checkBurned() {
    for (const p of loadRecent().filter((r) => r.expire === "burn" && !r.read)) {
      try {
        const res = await fetch(new URL(p.url).pathname, { method: "HEAD" });
        if (res.status === 404) patchRecent(p.url, { read: true });
      } catch { return; }
    }
  }

  /* ---------- start ---------- */

  PastebinI18n.onChange(() => {
    updateEditor();
    updateOptions();
    updateResult();
    renderRecent();
  });

  // "Edit a copy" on the view page hands the content over through this tab.
  try {
    const draft = JSON.parse(sessionStorage.getItem("pastebin-draft"));
    sessionStorage.removeItem("pastebin-draft");
    if (draft) setContent(draft.content, draft.lang);
  } catch { /* nothing to restore */ }

  updateEditor();
  updateOptions();
  renderRecent();
  checkBurned();
  // Not on phones, where focusing would open the keyboard over the page.
  if (!location.hash && matchMedia("(min-width: 901px)").matches) textarea.focus({ preventScroll: true });

  function goToEditor() {
    if (created) $("newBtn").click();
    $("create").scrollIntoView();
    textarea.focus({ preventScroll: true });
  }
  document.querySelectorAll("[data-create]").forEach((el) => {
    el.addEventListener("click", (e) => { e.preventDefault(); goToEditor(); });
  });
  document.querySelectorAll("[data-use-expire]").forEach((el) => {
    el.addEventListener("click", () => {
      goToEditor();
      const radio = document.querySelector(`input[name="expire"][value="${el.dataset.useExpire}"]`);
      radio.checked = true;
      syntax.value = el.dataset.useSyntax;
      syntax.dispatchEvent(new Event("change"));
      showToast(t("uses.ready"));
    });
  });
  addEventListener("focus", checkBurned);
})();
