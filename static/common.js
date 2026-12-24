// Helpers shared by the create and view pages.
const t = PastebinI18n.t;

let toastTimer;
function showToast(msg) {
  const toast = document.getElementById("toast");
  toast.textContent = msg;
  toast.classList.add("show");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => toast.classList.remove("show"), 3200);
}

async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    return false;
  }
}

async function copyWithToast(text) {
  showToast(t((await copyText(text)) ? "toast.copied" : "toast.copyFailed"));
}

function countLines(text) {
  let n = 1;
  for (let i = text.indexOf("\n"); i !== -1; i = text.indexOf("\n", i + 1)) n++;
  return n;
}

function lineNumbers(n) {
  return Array.from({ length: n }, (_, i) => i + 1).join("\n");
}

function formatSize(text) {
  const bytes = new Blob([text]).size;
  const nf = new Intl.NumberFormat(PastebinI18n.numberLocale(), { maximumFractionDigits: 1 });
  if (bytes < 1024) return `${nf.format(bytes)} B`;
  if (bytes < 1048576) return `${nf.format(bytes / 1024)} KB`;
  return `${nf.format(bytes / 1048576)} MB`;
}

function formatStats(text) {
  const n = countLines(text);
  const lines = t(n === 1 ? "stats.line" : "stats.lines", {
    n: n.toLocaleString(PastebinI18n.numberLocale()),
  });
  return `${lines} · ${formatSize(text)}`;
}

function relativeTime(date) {
  const minutes = Math.max(0, Math.round((date - Date.now()) / 60000));
  const rel = new Intl.RelativeTimeFormat(PastebinI18n.numberLocale());
  if (minutes >= 2880) return rel.format(Math.round(minutes / 1440), "day");
  if (minutes >= 120) return rel.format(Math.round(minutes / 60), "hour");
  return rel.format(minutes, "minute");
}

// Replaces a <select> with an in-page list. The native popup is drawn by the
// system and behaves differently across browsers; the <select> stays as the
// source of truth (options, value and "change" event).
function enhanceSelect(select) {
  const box = document.createElement("div");
  const btn = document.createElement("button");
  const list = document.createElement("ul");
  const options = [...select.options];
  let active = -1;
  let typed = "";
  let typedAt = 0;
  let swallowKeyup = false;

  box.className = "dropdown";
  btn.type = "button";
  btn.id = `${select.id}Btn`;
  btn.className = "dropdown-btn";
  btn.setAttribute("role", "combobox");
  btn.setAttribute("aria-haspopup", "listbox");
  btn.setAttribute("aria-controls", `${select.id}List`);
  list.id = `${select.id}List`;
  list.className = "dropdown-list";
  list.setAttribute("role", "listbox");

  const label = document.querySelector(`label[for="${select.id}"]`);
  if (label) label.htmlFor = btn.id;
  else btn.dataset.i18nLabel = select.dataset.i18nLabel;

  const items = options.map((option, i) => {
    const li = document.createElement("li");
    li.id = `${list.id}-${i}`;
    li.setAttribute("role", "option");
    li.addEventListener("click", () => choose(i));
    li.addEventListener("pointermove", () => { if (active !== i) setActive(i, false); });
    list.append(li);
    return li;
  });

  function sync() {
    btn.textContent = select.selectedOptions[0].textContent;
    items.forEach((li, i) => {
      li.textContent = options[i].textContent;
      li.setAttribute("aria-selected", String(options[i].selected));
    });
  }

  function setActive(i, scroll = true) {
    active = Math.min(Math.max(i, 0), items.length - 1);
    items.forEach((li, n) => li.classList.toggle("active", n === active));
    btn.setAttribute("aria-activedescendant", items[active].id);
    if (scroll) {
      const li = items[active];
      if (li.offsetTop < list.scrollTop) list.scrollTop = li.offsetTop;
      const end = li.offsetTop + li.offsetHeight - list.clientHeight;
      if (end > list.scrollTop) list.scrollTop = end;
    }
  }

  function toggle(open) {
    list.hidden = !open;
    btn.setAttribute("aria-expanded", String(open));
    if (open) setActive(select.selectedIndex);
    else btn.removeAttribute("aria-activedescendant");
  }

  function choose(i) {
    toggle(false);
    btn.focus();
    if (select.selectedIndex === i) return;
    select.selectedIndex = i;
    select.dispatchEvent(new Event("change"));
  }

  btn.addEventListener("click", () => toggle(list.hidden));
  btn.addEventListener("keydown", (e) => {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      if (list.hidden) toggle(true);
      else setActive(active + (e.key === "ArrowDown" ? 1 : -1));
    } else if (list.hidden) {
      return; // Enter and Space open it through the button's own click
    } else if (e.key === "Home" || e.key === "End") {
      e.preventDefault();
      setActive(e.key === "Home" ? 0 : items.length - 1);
    } else if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      swallowKeyup = e.key === " ";
      choose(active);
    } else if (e.key === "Escape") {
      e.preventDefault();
      toggle(false);
    } else if (e.key.length === 1) {
      const now = Date.now();
      typed = (now - typedAt > 800 ? "" : typed) + e.key.toLowerCase();
      typedAt = now;
      const i = options.findIndex((o) => o.textContent.toLowerCase().startsWith(typed));
      if (i !== -1) setActive(i);
    }
  });
  // Space clicks on keyup, which would reopen the list right after choosing.
  btn.addEventListener("keyup", (e) => {
    if (e.key === " " && swallowKeyup) e.preventDefault();
    swallowKeyup = false;
  });
  list.addEventListener("mousedown", (e) => e.preventDefault()); // keep focus on the button
  document.addEventListener("pointerdown", (e) => { if (!box.contains(e.target)) toggle(false); });
  btn.addEventListener("blur", () => { if (document.hasFocus()) toggle(false); });

  select.addEventListener("change", sync);
  PastebinI18n.onChange(sync);
  select.before(box);
  box.append(btn, list, select);
  select.hidden = true;
  toggle(false);
  sync();
}

document.querySelectorAll("select:not([hidden])").forEach(enhanceSelect);
