(function (global) {
  "use strict";

  const STORAGE_KEY = "pastebin-lang";

  const messages = {
    en: {
      "meta.title": "GFONSECA Pastebin — Smart Code Sharing",
      "meta.description": "Paste, share, and view code, JSON, and logs in seconds.",
      "meta.viewTitle": "Paste {id} — Viewer",
      "badge.online": "v1.0 · Online",
      "tagline":
        "The fastest, most elegant way to share logs, code, JSON, and scripts — with instant links.",
      "pill.instant": "Instant",
      "pill.secure": "Secure link",
      "pill.cli": "CLI · cURL & Wget",
      "pill.syntax": "Syntax highlight",
      "editor.status": "Server ready",
      "editor.placeholder":
        "// Paste or type your code here…\n// Ctrl+Enter to generate the link",
      "editor.chars": "{n} characters",
      "editor.line": "{n} line",
      "editor.lines": "{n} lines",
      "btn.create": "Create secure link",
      "btn.generating": "Generating link…",
      "cli.title": "Via terminal (POST)",
      "cli.example":
        "cat file | curl --data-binary @- '{origin}/paste?lang={lang}&expire={expire}'",
      "result.title": "Link generated successfully",
      "btn.copyLink": "Copy link",
      "btn.copied": "Copied!",
      "share.title": "Download commands (click to copy)",
      "share.copy": "copy",
      "share.copyTitle": "Click to copy",
      "share.raw": "View plain text (RAW)",
      "footer.madeWith": "Built with Go ·",
      "footer.createNew": "Create new paste",
      "view.title": "View",
      "view.titleAccent": " Paste",
      "btn.raw": "Plain text (RAW)",
      "btn.copyCode": "Copy code",
      "btn.home": "Home",
      "btn.fullscreen": "Fullscreen",
      "btn.exitFullscreen": "Exit fullscreen",
      "meta.bytesLines": "{bytes} bytes · {lines}",
      "meta.line": "line",
      "meta.lines": "lines",
      "toast.error": "Could not save the paste. Please try again.",
      "expire.label": "Link expires in",
      "expire.1d": "1 day",
      "expire.7d": "7 days",
      "expire.15d": "15 days",
      "expire.burn": "🔥 Burn after reading",
      "expire.hint": "After that, the content is deleted from the server.",
      "expire.hintBurn": "Deleted as soon as it is opened once. If nobody opens it, it is deleted after 15 days.",
      "result.1d": "Saved and ready to share. Expires in 1 day.",
      "result.7d": "Saved and ready to share. Expires in 7 days.",
      "result.15d": "Saved and ready to share. Expires in 15 days.",
      "result.burn": "Works only once: if you reveal it yourself, the recipient will not be able to read it.",
      "toast.tooLarge": "Paste too large (max 10 MB).",
      "view.expires": "Expires {when}",
      "view.burnedChip": "🔥 Destroyed",
      "view.burned": "This paste has been destroyed on the server. Copy what you need now: it cannot be opened again.",
      "burn.title": "This paste can only be read once",
      "burn.text": "Opening it permanently deletes it from the server. Make sure you are ready to read or copy the content.",
      "burn.reveal": "Reveal and destroy",
      "gone.title": "Paste not found",
      "gone.text": "The link may have expired, already been read and destroyed, or never existed.",
      "lang.label": "Language",
      "syntax.label": "Format",
    },
    pt: {
      "meta.title": "GFONSECA Pastebin — Compartilhamento Inteligente de Código",
      "meta.description":
        "Cole, compartilhe e visualize código, JSON e logs em segundos.",
      "meta.viewTitle": "Paste {id} — Visualizador",
      "badge.online": "v1.0 · Online",
      "tagline":
        "A forma mais rápida e elegante de compartilhar logs, códigos, JSON e scripts — com link instantâneo.",
      "pill.instant": "Instantâneo",
      "pill.secure": "Link seguro",
      "pill.cli": "CLI · cURL & Wget",
      "pill.syntax": "Syntax highlight",
      "editor.status": "Servidor pronto",
      "editor.placeholder":
        "// Cole ou digite seu código aqui…\n// Ctrl+Enter para gerar o link",
      "editor.chars": "{n} caracteres",
      "editor.line": "{n} linha",
      "editor.lines": "{n} linhas",
      "btn.create": "Criar link seguro",
      "btn.generating": "Gerando link…",
      "cli.title": "Via terminal (POST)",
      "cli.example":
        "cat arquivo | curl --data-binary @- '{origin}/paste?lang={lang}&expire={expire}'",
      "result.title": "Link gerado com sucesso",
      "btn.copyLink": "Copiar link",
      "btn.copied": "Copiado!",
      "share.title": "Comandos para download (clique para copiar)",
      "share.copy": "copiar",
      "share.copyTitle": "Clique para copiar",
      "share.raw": "Visualizar texto puro (RAW)",
      "footer.madeWith": "Feito com Go ·",
      "footer.createNew": "Criar novo paste",
      "view.title": "Visualizar",
      "view.titleAccent": " Paste",
      "btn.raw": "Texto puro (RAW)",
      "btn.copyCode": "Copiar código",
      "btn.home": "Início",
      "btn.fullscreen": "Tela cheia",
      "btn.exitFullscreen": "Sair da tela cheia",
      "meta.bytesLines": "{bytes} bytes · {lines}",
      "meta.line": "linha",
      "meta.lines": "linhas",
      "toast.error": "Não foi possível salvar o paste. Tente novamente.",
      "expire.label": "O link expira em",
      "expire.1d": "1 dia",
      "expire.7d": "7 dias",
      "expire.15d": "15 dias",
      "expire.burn": "🔥 Queimar ao ler",
      "expire.hint": "Depois disso, o conteúdo é apagado do servidor.",
      "expire.hintBurn": "Apagado assim que for aberto uma vez. Se ninguém abrir, é apagado após 15 dias.",
      "result.1d": "Salvo e pronto para compartilhar. Expira em 1 dia.",
      "result.7d": "Salvo e pronto para compartilhar. Expira em 7 dias.",
      "result.15d": "Salvo e pronto para compartilhar. Expira em 15 dias.",
      "result.burn": "Funciona só uma vez: se você mesmo revelar, o destinatário não conseguirá ler.",
      "toast.tooLarge": "Paste muito grande (máx. 10 MB).",
      "view.expires": "Expira {when}",
      "view.burnedChip": "🔥 Destruído",
      "view.burned": "Este paste já foi destruído no servidor. Copie o que precisar agora: não será possível abri-lo de novo.",
      "burn.title": "Este paste só pode ser lido uma vez",
      "burn.text": "Ao abrir, ele é apagado do servidor para sempre. Confirme que você está pronto para ler ou copiar o conteúdo.",
      "burn.reveal": "Revelar e destruir",
      "gone.title": "Paste não encontrado",
      "gone.text": "O link pode ter expirado, já ter sido lido e destruído, ou nunca ter existido.",
      "lang.label": "Idioma",
      "syntax.label": "Formato",
    },
  };

  let currentLang = "en";
  const listeners = [];

  function detectLanguage() {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved === "en" || saved === "pt") return saved;

    const nav = (navigator.language || navigator.userLanguage || "en").toLowerCase();
    return nav.startsWith("pt") ? "pt" : "en";
  }

  // Variables available to every message, e.g. {origin} in CLI examples.
  const defaultVars = { origin: global.location.origin };

  function format(key, vars) {
    let text = messages[currentLang][key] || messages.en[key];
    if (!text) return null;
    Object.entries({ ...defaultVars, ...vars }).forEach(([k, v]) => {
      text = text.replace(new RegExp(`\\{${k}\\}`, "g"), String(v));
    });
    return text;
  }

  function t(key, vars) {
    return format(key, vars) || key;
  }

  function localeTag() {
    return currentLang === "pt" ? "pt-BR" : "en";
  }

  function numberLocale() {
    return currentLang === "pt" ? "pt-BR" : "en-US";
  }

  function applyLanguage(lang) {
    if (!messages[lang]) lang = "en";
    currentLang = lang;
    localStorage.setItem(STORAGE_KEY, lang);

    document.documentElement.lang = localeTag();

    document.querySelectorAll("[data-i18n]").forEach((el) => {
      const text = format(el.dataset.i18n);
      if (text) el.textContent = text;
    });

    document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
      const text = format(el.dataset.i18nPlaceholder);
      if (text) el.placeholder = text;
    });

    document.querySelectorAll("[data-i18n-title]").forEach((el) => {
      const text = format(el.dataset.i18nTitle);
      if (text) el.title = text;
    });

    const metaDesc = document.querySelector('meta[name="description"]');
    if (metaDesc && document.body.dataset.page === "index") {
      metaDesc.content = t("meta.description");
    }

    if (document.body.dataset.page === "index") {
      document.title = t("meta.title");
    } else if (document.body.dataset.page === "view") {
      const id = document.body.dataset.pasteId || "";
      document.title = t("meta.viewTitle", { id });
    } else {
      document.title = t(`${document.body.dataset.page}.title`);
    }

    document.querySelectorAll(".lang-btn").forEach((btn) => {
      const active = btn.dataset.lang === currentLang;
      btn.classList.toggle("lang-btn--active", active);
      btn.setAttribute("aria-pressed", active ? "true" : "false");
    });

    listeners.forEach((fn) => fn(currentLang));
  }

  function setLanguage(lang) {
    applyLanguage(lang);
  }

  function onChange(fn) {
    listeners.push(fn);
  }

  function initLanguageSwitcher() {
    document.querySelectorAll(".lang-btn").forEach((btn) => {
      btn.addEventListener("click", () => setLanguage(btn.dataset.lang));
    });
  }

  function init() {
    applyLanguage(detectLanguage());
    initLanguageSwitcher();
  }

  global.PastebinI18n = {
    t,
    format,
    applyLanguage,
    setLanguage,
    onChange,
    getLanguage: () => currentLang,
    numberLocale,
    init,
  };

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }
})(window);
