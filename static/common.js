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
