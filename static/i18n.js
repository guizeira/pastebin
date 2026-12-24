(function (global) {
  "use strict";

  const STORAGE_KEY = "pastebin-lang";

  const messages = {
    en: {
      "meta.title": "GFONSECA Pastebin",
      "meta.description": "Paste, share, and view code, JSON, and logs in seconds.",
      "meta.viewTitle": "Paste {id}",
      "lang.label": "Language",
      "theme.toggle": "Switch between light and dark",
      "editor.label": "Paste content",
      "editor.placeholder": "Paste or type here, or drop a file",
      "editor.drop": "Drop the file to load it",
      "stats.line": "{n} line",
      "stats.lines": "{n} lines",
      "syntax.label": "Format",
      "syntax.auto": "Detect automatically",
      "syntax.text": "Plain text",
      "expire.label": "Link expires in",
      "expire.1d": "1 day",
      "expire.7d": "7 days",
      "expire.15d": "15 days",
      "expire.burn": "Burn after reading",
      "expire.hint": "After that, the content is deleted from the server.",
      "expire.hintBurn": "Deleted as soon as it is opened once. If nobody opens it, it is deleted after 15 days.",
      "btn.clear": "Clear",
      "btn.open": "Open file",
      "btn.create": "Create link",
      "btn.creating": "Creating…",
      "btn.copyLink": "Copy link",
      "btn.share": "Share",
      "btn.view": "Open",
      "btn.new": "New paste",
      "btn.copy": "Copy",
      "btn.copyShort": "Copy",
      "btn.raw": "Raw",
      "btn.wrap": "Wrap lines",
      "btn.download": "Download",
      "btn.edit": "Edit a copy",
      "btn.delete": "Delete",
      "btn.confirm": "Confirm",
      "btn.dismiss": "Remove",
      "result.title": "Link created",
      "result.copied": "Link created and copied",
      "result.1d": "Expires in 1 day.",
      "result.7d": "Expires in 7 days.",
      "result.15d": "Expires in 15 days.",
      "result.burn": "Works only once: if you reveal it yourself, the recipient will not be able to read it.",
      "result.link": "Link",
      "result.terminal": "Download in the terminal",
      "recent.title": "Your links",
      "recent.hint": "Listed only in this browser.",
      "recent.unread": "Burn after reading, not read yet",
      "recent.read": "Read and destroyed",
      "cli.title": "From the terminal",
      "cli.example": "cat file | curl --data-binary @- '{origin}/paste?{query}'",
      "view.expires": "Expires {when}",
      "view.burned": "This paste has been destroyed on the server. Copy what you need now: it cannot be opened again.",
      "burn.title": "This paste can only be read once",
      "burn.text": "Opening it permanently deletes it from the server. Make sure you are ready to read or copy the content.",
      "burn.reveal": "Reveal and destroy",
      "gone.title": "Paste not found",
      "gone.text": "The link may have expired, already been read and destroyed, or never existed.",
      "toast.copied": "Copied",
      "toast.copyFailed": "Could not copy. Select the text and copy it manually.",
      "toast.error": "Could not save the paste. Please try again.",
      "toast.tooLarge": "Paste too large (max 10 MB).",
      "toast.binary": "This file is not text.",
      "toast.deleted": "Paste deleted",
      "toast.deleteFailed": "Could not delete the paste. Please try again.",
      "toast.editTooLarge": "This paste is too large to edit here. Download it instead.",
    },
    pt: {
      "meta.title": "GFONSECA Pastebin",
      "meta.description": "Cole, compartilhe e visualize código, JSON e logs em segundos.",
      "meta.viewTitle": "Paste {id}",
      "lang.label": "Idioma",
      "theme.toggle": "Alternar entre claro e escuro",
      "editor.label": "Conteúdo do paste",
      "editor.placeholder": "Cole ou digite aqui, ou solte um arquivo",
      "editor.drop": "Solte o arquivo para carregar",
      "stats.line": "{n} linha",
      "stats.lines": "{n} linhas",
      "syntax.label": "Formato",
      "syntax.auto": "Detectar automaticamente",
      "syntax.text": "Texto simples",
      "expire.label": "O link expira em",
      "expire.1d": "1 dia",
      "expire.7d": "7 dias",
      "expire.15d": "15 dias",
      "expire.burn": "Queimar ao ler",
      "expire.hint": "Depois disso, o conteúdo é apagado do servidor.",
      "expire.hintBurn": "Apagado assim que for aberto uma vez. Se ninguém abrir, é apagado após 15 dias.",
      "btn.clear": "Limpar",
      "btn.open": "Abrir arquivo",
      "btn.create": "Criar link",
      "btn.creating": "Criando…",
      "btn.copyLink": "Copiar link",
      "btn.share": "Compartilhar",
      "btn.view": "Abrir",
      "btn.new": "Novo paste",
      "btn.copy": "Copiar",
      "btn.copyShort": "Copiar",
      "btn.raw": "Texto puro",
      "btn.wrap": "Quebrar linhas",
      "btn.download": "Baixar",
      "btn.edit": "Editar cópia",
      "btn.delete": "Apagar",
      "btn.confirm": "Confirmar",
      "btn.dismiss": "Remover",
      "result.title": "Link criado",
      "result.copied": "Link criado e copiado",
      "result.1d": "Expira em 1 dia.",
      "result.7d": "Expira em 7 dias.",
      "result.15d": "Expira em 15 dias.",
      "result.burn": "Funciona só uma vez: se você mesmo revelar, o destinatário não conseguirá ler.",
      "result.link": "Link",
      "result.terminal": "Baixar no terminal",
      "recent.title": "Seus links",
      "recent.hint": "Listados só neste navegador.",
      "recent.unread": "Queima ao ler, ainda não lido",
      "recent.read": "Lido e destruído",
      "cli.title": "Pelo terminal",
      "cli.example": "cat arquivo | curl --data-binary @- '{origin}/paste?{query}'",
      "view.expires": "Expira {when}",
      "view.burned": "Este paste já foi destruído no servidor. Copie o que precisar agora: não será possível abri-lo de novo.",
      "burn.title": "Este paste só pode ser lido uma vez",
      "burn.text": "Ao abrir, ele é apagado do servidor para sempre. Só continue se já puder ler ou copiar o conteúdo.",
      "burn.reveal": "Revelar e destruir",
      "gone.title": "Paste não encontrado",
      "gone.text": "O link pode ter expirado, já ter sido lido e destruído, ou nunca ter existido.",
      "toast.copied": "Copiado",
      "toast.copyFailed": "Não foi possível copiar. Selecione o texto e copie manualmente.",
      "toast.error": "Não foi possível salvar o paste. Tente novamente.",
      "toast.tooLarge": "Paste muito grande (máx. 10 MB).",
      "toast.binary": "Este arquivo não é de texto.",
      "toast.deleted": "Paste apagado",
      "toast.deleteFailed": "Não foi possível apagar o paste. Tente novamente.",
      "toast.editTooLarge": "Este paste é grande demais para editar aqui. Baixe o arquivo.",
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

    document.querySelectorAll("[data-i18n-label]").forEach((el) => {
      const text = format(el.dataset.i18nLabel);
      if (text) el.setAttribute("aria-label", text);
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
