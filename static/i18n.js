(function (global) {
  "use strict";

  const STORAGE_KEY = "pastebin-lang";

  const messages = {
    en: {
      "meta.title": "GFONSECA Pastebin: links that expire",
      "meta.description": "Share logs, code or a password with a link that is deleted on time or right after it is read. No sign-up.",
      "meta.viewTitle": "Paste {id}",
      "lang.label": "Language",
      "btn.email": "E-mail",
      "share.subject": "A link for you",
      "share.text": "Here is the link: {url}",
      "share.burn": "This link opens only once: {url}",
      "nav.uses": "When to use",
      "hero.free": "Free",
      "hero.noAccount": "No sign-up",
      "hero.source": "Code on GitHub",
      "chat.ask": "Can you send me the database password?",
      "chat.reply": "Here. It opens only once:",
      "chat.thanks": "Got it, thanks!",
      "uses.title": "What do you need to send?",
      "uses.text": "Pick one and the editor is set up for you.",
      "uses.ready": "All set. Paste the content.",
      "uses.password": "A password or key",
      "uses.passwordText": "Read once, then gone.",
      "uses.log": "An error log",
      "uses.logText": "Point support to the exact line.",
      "uses.config": "A config or query to review",
      "uses.configText": "With colors, and a copy anyone can edit.",
      "uses.quick": "Something just for today",
      "uses.quickText": "From one computer to another, without leaving it around.",
      "cmp.title": "Why not just paste it in the chat?",
      "cmp.chat": "Regular chat message",
      "cmp.where": "Where it stays",
      "cmp.whereChat": "In the conversation history",
      "cmp.whereUs": "On the server, only until it expires or is read",
      "cmp.who": "Who can read it later",
      "cmp.whoChat": "Anyone with access to the conversation",
      "cmp.whoUs": "Nobody, once it is deleted",
      "cmp.code": "Code and logs",
      "cmp.codeChat": "Often lose colors and alignment",
      "cmp.codeUs": "Colors, line numbers and a link to each line",
      "cmp.undo": "Sent it by mistake",
      "cmp.undoChat": "Depends on the app",
      "cmp.undoUs": "Delete it in your links list",
      "closing.text": "Free and no sign-up.",
      "nav.label": "Sections",
      "nav.terminal": "Terminal",
      "nav.faq": "Questions",
      "hero.title": "Links that disappear on time.",
      "hero.text": "Paste logs, code or a password, choose how long it lasts and send the link. When time is up, or as soon as someone reads it, the content is deleted.",
      "burnInfo.title": "A password sent in chat stays in the history. Here it does not.",
      "burnInfo.text": "Choose “Burn after reading” and the content is deleted from the server the first time it is opened.",
      "burnInfo.preview": "WhatsApp, Slack and Teams previews do not burn the link: a person has to confirm.",
      "burnInfo.status": "Your links list shows when it has been read.",
      "burnInfo.delete": "Sent it to the wrong person? Delete it before it is opened.",
      "cliInfo.title": "From the server to your colleague in one command.",
      "cliInfo.text": "Nothing to install: if the machine has curl, it can create a link. Terminal colors are kept.",
      "cliInfo.copy": "Click to copy. It follows the options chosen above.",
      "readInfo.title": "Point straight at the line that matters.",
      "readInfo.text": "Click a line number and the link opens on it, highlighted. The format is detected for you, from YAML and Nginx to SQL and diff.",
      "readInfo.more": "Readers can also copy, download or edit a copy.",
      "faq.title": "Good to know",
      "faq.accountQ": "Do I need an account?",
      "faq.accountA": "No. Paste, choose how long it lasts and send the link. Your links list is stored only in your browser.",
      "faq.whoQ": "Who can see what I paste?",
      "faq.whoA": "Anyone who has the link. The address is random and search engines are told not to index it.",
      "faq.cryptoQ": "Is the content encrypted?",
      "faq.cryptoA": "It travels over HTTPS and is stored as plain text on the server until it is deleted. If that is not enough for your case, encrypt it before pasting.",
      "faq.limitQ": "What are the limits?",
      "faq.limitA": "Text of up to 10 MB per paste, lasting 1, 7 or 15 days. A burn paste nobody opens is deleted after 15 days.",
      "closing.title": "Send it now. Let it disappear later.",
      "footer.source": "Source code on GitHub",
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
      "result.title": "Your link is ready",
      "result.copied": "Your link is ready and copied",
      "result.1d": "Expires in 1 day.",
      "result.7d": "Expires in 7 days.",
      "result.15d": "Expires in 15 days.",
      "result.burn": "Opens only once. Do not reveal it yourself, or the recipient will not be able to read it.",
      "result.link": "Link",
      "result.terminal": "Copy the terminal command",
      "recent.title": "Your links",
      "recent.hint": "Listed only in this browser.",
      "recent.unread": "Burn after reading, not read yet",
      "recent.read": "Read and destroyed",
      "cli.example": "cat file | curl --data-binary @- '{origin}/paste?{query}'",
      "view.expires": "Expires {when}",
      "view.burned": "This paste has been destroyed on the server. Copy what you need now: it cannot be opened again.",
      "burn.title": "This paste can only be read once",
      "burn.text": "Opening it permanently deletes it from the server. Make sure you are ready to read or copy the content.",
      "burn.reveal": "Reveal and destroy",
      "gone.title": "Paste not found",
      "gone.text": "The link may have expired, already been read and destroyed, or never existed.",
      "toast.copied": "Copied",
      "toast.empty": "Paste or type something first",
      "toast.copyFailed": "Could not copy. Select the text and copy it manually.",
      "toast.error": "Could not save the paste. Please try again.",
      "toast.tooLarge": "Paste too large (max 10 MB).",
      "toast.binary": "This file is not text.",
      "toast.deleted": "Paste deleted",
      "toast.deleteFailed": "Could not delete the paste. Please try again.",
      "toast.editTooLarge": "This paste is too large to edit here. Download it instead.",
    },
    pt: {
      "meta.title": "GFONSECA Pastebin: links que expiram",
      "meta.description": "Compartilhe logs, código ou uma senha com um link que é apagado no prazo ou logo depois de lido. Sem cadastro.",
      "meta.viewTitle": "Paste {id}",
      "lang.label": "Idioma",
      "btn.email": "E-mail",
      "share.subject": "Um link para você",
      "share.text": "Segue o link: {url}",
      "share.burn": "Este link só abre uma vez: {url}",
      "nav.uses": "Quando usar",
      "hero.free": "Grátis",
      "hero.noAccount": "Sem cadastro",
      "hero.source": "Código no GitHub",
      "chat.ask": "Me passa a senha do banco?",
      "chat.reply": "Aqui. Só abre uma vez:",
      "chat.thanks": "Peguei, valeu!",
      "uses.title": "O que você precisa mandar?",
      "uses.text": "Escolha e o editor já fica configurado.",
      "uses.ready": "Tudo pronto. Cole o conteúdo.",
      "uses.password": "Uma senha ou chave",
      "uses.passwordText": "Lida uma vez, some.",
      "uses.log": "Um log de erro",
      "uses.logText": "Aponte a linha exata para o suporte.",
      "uses.config": "Uma config ou query para revisar",
      "uses.configText": "Com cores, e uma cópia que qualquer um edita.",
      "uses.quick": "Algo só para hoje",
      "uses.quickText": "De um computador para outro, sem deixar por aí.",
      "cmp.title": "Por que não colar direto no chat?",
      "cmp.chat": "Mensagem comum no chat",
      "cmp.where": "Onde fica",
      "cmp.whereChat": "No histórico da conversa",
      "cmp.whereUs": "No servidor, só até vencer o prazo ou ser lido",
      "cmp.who": "Quem consegue ler depois",
      "cmp.whoChat": "Quem tiver acesso à conversa",
      "cmp.whoUs": "Ninguém, depois de apagado",
      "cmp.code": "Código e logs",
      "cmp.codeChat": "Costumam perder cores e alinhamento",
      "cmp.codeUs": "Cores, linhas numeradas e link para cada linha",
      "cmp.undo": "Mandou errado",
      "cmp.undoChat": "Depende do aplicativo",
      "cmp.undoUs": "Apague na lista “Seus links”",
      "closing.text": "Grátis e sem cadastro.",
      "nav.label": "Seções",
      "nav.terminal": "Terminal",
      "nav.faq": "Dúvidas",
      "hero.title": "Links que somem na hora certa.",
      "hero.text": "Cole logs, código ou uma senha, escolha o prazo e mande o link. Quando o prazo acaba, ou assim que alguém lê, o conteúdo é apagado.",
      "burnInfo.title": "Senha mandada no chat fica no histórico. Aqui, não.",
      "burnInfo.text": "Escolha “Queimar ao ler” e o conteúdo é apagado do servidor na primeira vez que for aberto.",
      "burnInfo.preview": "A prévia do WhatsApp, Slack ou Teams não queima o link: uma pessoa precisa confirmar.",
      "burnInfo.status": "A lista “Seus links” mostra quando ele foi lido.",
      "burnInfo.delete": "Mandou para a pessoa errada? Apague antes que ela abra.",
      "cliInfo.title": "Do servidor para o colega em um comando.",
      "cliInfo.text": "Nada para instalar: se a máquina tem curl, ela já cria o link. As cores do terminal são mantidas.",
      "cliInfo.copy": "Clique para copiar. Ele acompanha as opções escolhidas acima.",
      "readInfo.title": "Aponte direto para a linha que importa.",
      "readInfo.text": "Clique no número da linha e o link já abre nela, em destaque. O formato é detectado sozinho, de YAML e Nginx a SQL e diff.",
      "readInfo.more": "Quem lê também pode copiar, baixar ou editar uma cópia.",
      "faq.title": "Bom saber",
      "faq.accountQ": "Preciso de cadastro?",
      "faq.accountA": "Não. Cole, escolha o prazo e mande o link. A lista “Seus links” fica guardada só no seu navegador.",
      "faq.whoQ": "Quem consegue ver o que eu colo?",
      "faq.whoA": "Quem tiver o link. O endereço é aleatório e os buscadores são orientados a não indexá-lo.",
      "faq.cryptoQ": "O conteúdo é criptografado?",
      "faq.cryptoA": "Ele trafega por HTTPS e fica em texto simples no servidor até ser apagado. Se isso não basta para o seu caso, criptografe antes de colar.",
      "faq.limitQ": "Quais são os limites?",
      "faq.limitA": "Textos de até 10 MB por paste, com prazo de 1, 7 ou 15 dias. Um “queimar ao ler” que ninguém abre é apagado após 15 dias.",
      "closing.title": "Mande agora. Deixe sumir depois.",
      "footer.source": "Código-fonte no GitHub",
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
      "result.title": "Seu link está pronto",
      "result.copied": "Seu link está pronto e copiado",
      "result.1d": "Expira em 1 dia.",
      "result.7d": "Expira em 7 dias.",
      "result.15d": "Expira em 15 dias.",
      "result.burn": "Abre só uma vez. Não revele você mesmo, ou o destinatário não conseguirá ler.",
      "result.link": "Link",
      "result.terminal": "Copiar o comando de terminal",
      "recent.title": "Seus links",
      "recent.hint": "Listados só neste navegador.",
      "recent.unread": "Queima ao ler, ainda não lido",
      "recent.read": "Lido e destruído",
      "cli.example": "cat arquivo | curl --data-binary @- '{origin}/paste?{query}'",
      "view.expires": "Expira {when}",
      "view.burned": "Este paste já foi destruído no servidor. Copie o que precisar agora: não será possível abri-lo de novo.",
      "burn.title": "Este paste só pode ser lido uma vez",
      "burn.text": "Ao abrir, ele é apagado do servidor para sempre. Só continue se já puder ler ou copiar o conteúdo.",
      "burn.reveal": "Revelar e destruir",
      "gone.title": "Paste não encontrado",
      "gone.text": "O link pode ter expirado, já ter sido lido e destruído, ou nunca ter existido.",
      "toast.copied": "Copiado",
      "toast.empty": "Cole ou digite algo primeiro",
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
