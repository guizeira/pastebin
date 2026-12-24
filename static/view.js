(function () {
  "use strict";

  const HIGHLIGHT_MAX = 400000; // larger pastes would freeze the tab
  const BUILT_IN = ["html", "javascript"]; // shipped in prism.js
  const WRAP_KEY = "pastebin-wrap";

  const $ = (id) => document.getElementById(id);
  const source = $("source").value;
  const code = $("code");
  const syntax = $("syntax");
  const gutter = $("lineGutter");
  const mark = $("lineMark");
  const scroller = $("codeScroll");
  const hasAnsi = document.body.dataset.hasAnsi === "1";
  const version = new URL(document.currentScript.src).search;
  const totalLines = countLines(source);

  /* ---------- highlight ---------- */

  const loaded = {};
  function loadGrammar(lang) {
    if (lang === "text" || BUILT_IN.includes(lang)) return Promise.resolve();
    return (loaded[lang] ||= new Promise((resolve, reject) => {
      const s = document.createElement("script");
      s.src = `/static/prism-${lang}.min.js${version}`;
      s.onload = resolve;
      s.onerror = reject;
      document.head.append(s);
    }));
  }

  async function highlight() {
    const lang = syntax.value;
    code.textContent = source;
    if (hasAnsi || lang === "text" || source.length > HIGHLIGHT_MAX) return;
    try {
      await loadGrammar(lang);
      if (syntax.value !== lang) return;
      code.innerHTML = Prism.highlight(source, Prism.languages[lang], lang);
    } catch { /* plain text is already on screen */ }
  }

  syntax.addEventListener("change", () => {
    const url = new URL(location.href);
    url.searchParams.set("lang", syntax.value);
    history.replaceState(null, "", url);
    highlight();
  });

  /* ---------- lines ---------- */

  const lineHeight = () => parseFloat(getComputedStyle(gutter).lineHeight);

  function markLines(scroll) {
    const m = /^#L(\d+)(?:-L?(\d+))?$/.exec(location.hash);
    const from = m ? Math.min(+m[1], +(m[2] || m[1])) : 0;
    const to = m ? Math.min(Math.max(+m[1], +(m[2] || m[1])), totalLines) : 0;
    mark.hidden = !from || from > totalLines;
    if (mark.hidden) return;
    const h = lineHeight();
    mark.style.top = `${gutter.offsetTop + parseFloat(getComputedStyle(gutter).paddingTop) + (from - 1) * h}px`;
    mark.style.height = `${(to - from + 1) * h}px`;
    if (scroll) scroller.scrollTop = mark.offsetTop - scroller.clientHeight / 3;
  }

  gutter.addEventListener("click", (e) => {
    const y = e.clientY - gutter.getBoundingClientRect().top - parseFloat(getComputedStyle(gutter).paddingTop);
    const line = Math.min(Math.max(Math.floor(y / lineHeight()) + 1, 1), totalLines);
    const start = /^#L(\d+)/.exec(location.hash);
    const hash = e.shiftKey && start ? `#L${start[1]}-L${line}` : `#L${line}`;
    history.replaceState(null, "", location.hash === hash ? location.pathname + location.search : hash);
    markLines(false);
  });
  addEventListener("hashchange", () => markLines(true));

  // Numbers cannot line up with wrapped lines, so wrapping hides them.
  function setWrap(on) {
    scroller.classList.toggle("wrap", on);
    $("wrapBtn").setAttribute("aria-pressed", String(on));
    localStorage.setItem(WRAP_KEY, on ? "1" : "0");
  }
  $("wrapBtn").addEventListener("click", () => setWrap(!scroller.classList.contains("wrap")));

  /* ---------- actions ---------- */

  $("copyBtn").addEventListener("click", () => copyWithToast(source));

  $("downloadBtn").addEventListener("click", () => {
    const ext = hasAnsi ? "log" : syntax.selectedOptions[0].dataset.ext;
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([source], { type: "text/plain" }));
    a.download = `${document.body.dataset.pasteId}.${ext}`;
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 10000);
  });

  $("editBtn").addEventListener("click", () => {
    try {
      sessionStorage.setItem("pastebin-draft", JSON.stringify({ content: source, lang: syntax.value }));
    } catch {
      showToast(t("toast.editTooLarge"));
      return;
    }
    // A burned paste only exists in this tab: keep it open.
    if (document.querySelector(".burn-banner")) {
      window.open("/", "_blank");
      sessionStorage.removeItem("pastebin-draft");
    } else {
      location.href = "/";
    }
  });

  /* ---------- meta ---------- */

  function updateMeta() {
    $("size").textContent = formatStats(source);
    const el = $("expires");
    if (!el) return;
    const date = new Date(el.dataset.expires);
    el.textContent = t("view.expires", { when: relativeTime(date) });
    el.title = date.toLocaleString(PastebinI18n.numberLocale());
  }
  PastebinI18n.onChange(updateMeta);
  setInterval(updateMeta, 60000);

  gutter.textContent = lineNumbers(totalLines);
  setWrap(localStorage.getItem(WRAP_KEY) === "1");
  updateMeta();
  if (!hasAnsi) highlight();
  markLines(true);
  document.fonts.ready.then(() => markLines(true));
})();
