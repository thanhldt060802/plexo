/*
 * Dùng chung cho mọi prototype HTML trong docs/prototypes.
 * - Theme: cùng biến màu với src/app/globals.css + tailwind.config.ts của plexo-main-ui / plexo-caro-game-ui.
 * - Thanh công cụ: chọn trạng thái màn hình (mỗi <template data-state>), sáng/tối, ẩn thanh.
 * - Bàn cờ Caro: <div role="grid" data-board="x,y,X[l|w];..." data-disabled="0|1"> được dựng lại thành 15×15 ô
 *   với đúng class của atoms/BoardCell.tsx (l = nước cuối, w = thuộc chuỗi thắng).
 * Không phụ thuộc build: mở thẳng file HTML bằng trình duyệt (cần mạng để tải Tailwind CDN).
 */
(function () {
  var me = document.currentScript;
  var meta = { app: me.dataset.app || "", spec: me.dataset.spec || "", status: me.dataset.status || "" };

  // ---- Theme ----
  window.tailwind = window.tailwind || {};
  var color = function (n) { return "hsl(var(--" + n + ") / <alpha-value>)"; };
  tailwind.config = {
    darkMode: "class",
    theme: { extend: { colors: {
      background: color("background"), foreground: color("foreground"),
      muted: { DEFAULT: color("muted"), foreground: color("muted-foreground") },
      border: color("border"),
      primary: { DEFAULT: color("primary"), foreground: color("primary-foreground") },
      destructive: { DEFAULT: color("destructive"), foreground: color("destructive-foreground") },
    } } },
  };
  var css = document.createElement("style");
  css.type = "text/tailwindcss";
  css.textContent =
    "@layer base{:root{--background:0 0% 100%;--foreground:222 47% 11%;--muted:210 40% 96%;--muted-foreground:215 16% 47%;" +
    "--border:214 32% 91%;--primary:221 83% 53%;--primary-foreground:0 0% 100%;--destructive:0 72% 51%;--destructive-foreground:0 0% 100%}" +
    ".dark{--background:222 47% 7%;--foreground:210 40% 98%;--muted:217 33% 17%;--muted-foreground:215 20% 65%;--border:217 33% 20%;" +
    "--primary:217 91% 60%;--primary-foreground:222 47% 11%;--destructive:0 63% 45%;--destructive-foreground:0 0% 100%}" +
    "*{@apply border-border}}";
  document.head.appendChild(css);

  var stored = localStorage.getItem("plexo-proto-theme");
  var dark = stored ? stored === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
  document.documentElement.classList.toggle("dark", dark);

  // ---- Bàn cờ ----
  var BASE = "flex aspect-square items-center justify-center border-b border-r border-border text-[min(3.2vw,1.1rem)] " +
    "focus-visible:relative focus-visible:z-10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary";
  function renderBoard(el) {
    var size = 15, disabled = el.dataset.disabled === "1", stones = {};
    (el.dataset.board || "").split(";").filter(Boolean).forEach(function (s) {
      var p = s.split(","); stones[p[0] + "," + p[1]] = p[2];
    });
    var html = "";
    for (var y = 0; y < size; y++) for (var x = 0; x < size; x++) {
      var st = stones[x + "," + y] || "", side = st.charAt(0), flag = st.charAt(1);
      var cls = BASE;
      cls += flag === "w" ? " bg-emerald-200 dark:bg-emerald-500/30" : flag === "l" ? " bg-amber-100 dark:bg-amber-500/20" : " bg-background";
      if (!side && !disabled) cls += " hover:bg-muted";
      if (disabled) cls += " cursor-default";
      var mark = side === "X" ? '<span aria-hidden="true" class="select-none font-black leading-none text-primary">✕</span>'
        : side === "O" ? '<span aria-hidden="true" class="select-none font-black leading-none text-rose-500">◯</span>' : "";
      html += '<button type="button" class="' + cls + '" aria-label="Ô cột ' + (x + 1) + ", hàng " + (y + 1) + ": " +
        (side || "-") + '"' + (disabled ? " disabled" : "") + ">" + mark + "</button>";
    }
    el.innerHTML = html;
  }

  // ---- Trạng thái + thanh công cụ ----
  function boot() {
    var tpls = Array.prototype.slice.call(document.querySelectorAll("template[data-state]"));
    var root = document.createElement("div");
    root.id = "proto-root";
    document.body.appendChild(root);

    function show(key) {
      var t = tpls.filter(function (x) { return x.dataset.state === key; })[0] || tpls[0];
      if (!t) return;
      root.innerHTML = "";
      root.appendChild(t.content.cloneNode(true));
      root.querySelectorAll("[data-board]").forEach(renderBoard);
      // Prototype tĩnh: chặn submit form để không tải lại trang.
      root.querySelectorAll("form").forEach(function (f) { f.addEventListener("submit", function (e) { e.preventDefault(); }); });
      sel.value = t.dataset.state;
      history.replaceState(null, "", "#" + t.dataset.state);
    }

    var bar = document.createElement("div");
    bar.setAttribute("data-proto-toolbar", "");
    bar.style.cssText = "position:fixed;left:12px;bottom:12px;z-index:9999;display:flex;gap:6px;align-items:center;" +
      "padding:6px 8px;border-radius:10px;font:12px/1.2 system-ui,sans-serif;background:#111827;color:#f9fafb;" +
      "box-shadow:0 4px 16px rgba(0,0,0,.35);max-width:calc(100vw - 24px);flex-wrap:wrap";
    var info = document.createElement("span");
    info.textContent = "Prototype · " + meta.app + " · " + meta.status;
    info.title = "Spec: docs/specs/" + meta.spec;
    info.style.opacity = ".75";
    var sel = document.createElement("select");
    sel.style.cssText = "background:#1f2937;color:inherit;border:1px solid #374151;border-radius:6px;padding:2px 4px;max-width:60vw";
    tpls.forEach(function (t) {
      var o = document.createElement("option"); o.value = t.dataset.state; o.textContent = t.dataset.label || t.dataset.state; sel.appendChild(o);
    });
    sel.onchange = function () { show(sel.value); };
    function btn(label, fn) {
      var b = document.createElement("button"); b.type = "button"; b.textContent = label; b.onclick = fn;
      b.style.cssText = "background:#1f2937;color:inherit;border:1px solid #374151;border-radius:6px;padding:2px 8px;cursor:pointer";
      return b;
    }
    var themeBtn = btn(dark ? "Sáng" : "Tối", function () {
      dark = !dark; document.documentElement.classList.toggle("dark", dark);
      localStorage.setItem("plexo-proto-theme", dark ? "dark" : "light"); themeBtn.textContent = dark ? "Sáng" : "Tối";
    });
    var hideBtn = btn("Ẩn", function () { bar.style.display = "none"; });
    bar.append(info, sel, themeBtn, hideBtn);
    document.body.appendChild(bar);
    window.addEventListener("keydown", function (e) { if (e.key === "`") bar.style.display = bar.style.display === "none" ? "flex" : "none"; });

    window.addEventListener("hashchange", function () { if (location.hash.slice(1) !== sel.value) show(location.hash.slice(1)); });
    show(location.hash.slice(1));
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", boot); else boot();
})();
