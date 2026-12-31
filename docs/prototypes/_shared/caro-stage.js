/*
 * Khung ngang 16:9 cho prototype giao diện game Caro (SPEC-0012). Nạp SAU proto.js và caro-theme.js.
 * - [data-stage]: khung logic 960×540, tự co giãn vừa cửa sổ (viền đen hai bên / trên dưới), như Scale Manager
 *   của Phaser (chế độ FIT) và lớp React phủ lên cùng tọa độ.
 * - [data-include="<tên>"]: thay bằng nội dung <template data-part="<tên>"> trong cùng file (dùng lại thanh trên, nền…).
 * - <i data-icon="<tên>" class="…">: icon lucide (SVG inline), giữ class.
 * - [data-svg-board="x,y,X[l|w];…"]: bàn cờ 15×15 GIỮ CHỖ cho canvas Phaser (l = nước cuối, w = chuỗi thắng,
 *   data-hover="x,y" = ô đang trỏ, data-preview="X|O" = quân mờ ở ô đang trỏ).
 * - Thông báo xoay ngang: tự hiện khi màn hình dọc trên thiết bị cảm ứng (giống UI thật); trạng thái "rotate" của
 *   prototype ép hiện bằng [data-force-rotate].
 * - Danh sách cuộn trong khung (.overflow-y-auto / .overflow-auto): ẩn thanh cuộn, mờ dần mép trên / dưới khi còn nội dung.
 * - Màn chắn toàn màn hình: chỉ hiện khi trạng thái ép bằng [data-force-fullscreen="desktop|phone|match|iphone"]
 *   (prototype không bắt người xem bật toàn màn hình).
 * Không có logic thật.
 */
(function () {
  var W = 960, H = 540;

  var css = document.createElement("style");
  css.textContent =
    "html,body{height:100%;margin:0;background:#050b08;overflow:hidden}" +
    ".stage-viewport{position:fixed;inset:0;display:flex;align-items:center;justify-content:center;background:#050b08}" +
    "[data-stage]{position:relative;flex:none;width:" + W + "px;height:" + H + "px;transform-origin:center center;overflow:hidden;" +
    "font-family:ui-rounded,'Nunito','Segoe UI',system-ui,sans-serif;color:#f5f1e8}" +
    ".rotate-notice{position:fixed;inset:0;z-index:9000;display:none}" +
    "@media (orientation: portrait) and (pointer: coarse){.rotate-notice{display:flex}}" +
    ".rotate-notice[data-force]{display:flex}" +
    "@keyframes caro-tilt{0%,20%{transform:rotate(0)}50%,80%{transform:rotate(-90deg)}100%{transform:rotate(0)}}" +
    ".caro-tilt{animation:caro-tilt 2.4s ease-in-out infinite}" +
    "@keyframes caro-pulse{0%,100%{opacity:1}50%{opacity:.45}}.caro-pulse{animation:caro-pulse 1s ease-in-out infinite}" +
    // Danh sách cuộn (SPEC-0012 §Khung ngang): ẩn thanh cuộn, mờ dần ở mép còn nội dung.
    "[data-stage] *{scrollbar-width:none}[data-stage] *::-webkit-scrollbar{display:none}" +
    ".caro-scroll[data-fade=bottom]{-webkit-mask-image:linear-gradient(to bottom,#000 calc(100% - 28px),transparent);mask-image:linear-gradient(to bottom,#000 calc(100% - 28px),transparent)}" +
    ".caro-scroll[data-fade=top]{-webkit-mask-image:linear-gradient(to bottom,transparent,#000 28px);mask-image:linear-gradient(to bottom,transparent,#000 28px)}" +
    ".caro-scroll[data-fade=both]{-webkit-mask-image:linear-gradient(to bottom,transparent,#000 28px,#000 calc(100% - 28px),transparent);mask-image:linear-gradient(to bottom,transparent,#000 28px,#000 calc(100% - 28px),transparent)}" +
    // Màn chắn iPhone: dọc một cột; ngang (khung thấp ~375px) hai cột; vẫn cuộn được nếu thiếu chỗ.
    ".ios-gate{position:fixed;inset:0;z-index:9100;overflow-y:auto;background:rgba(7,17,13,.96);color:#f5f1e8;" +
    "padding:max(16px,env(safe-area-inset-top)) max(16px,env(safe-area-inset-right)) max(16px,env(safe-area-inset-bottom)) max(16px,env(safe-area-inset-left));" +
    "display:flex;box-sizing:border-box}" +
    ".ios-gate-in{margin:auto;width:100%;max-width:22rem;display:flex;flex-direction:column;align-items:center;gap:14px;text-align:center}" +
    ".ios-gate-head{display:flex;flex-direction:column;align-items:center;gap:10px}" +
    ".ios-gate-steps{width:100%;display:flex;flex-direction:column;align-items:center;gap:10px}" +
    ".ios-gate-icon{width:64px;height:64px}.ios-gate-icon svg{width:38px;height:38px}" +
    "@media (orientation: landscape){" +
    ".ios-gate-in{max-width:44rem;flex-direction:row;align-items:center;gap:28px;text-align:left}" +
    ".ios-gate-head{flex:1;align-items:flex-start}.ios-gate-steps{flex:1}" +
    ".ios-gate-icon{width:48px;height:48px}.ios-gate-icon svg{width:28px;height:28px}}";
  document.head.appendChild(css);

  var P = {
    history: '<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l4 2"/>',
    trophy: '<path d="M6 9H4.5a2.5 2.5 0 0 1 0-5H6"/><path d="M18 9h1.5a2.5 2.5 0 0 0 0-5H18"/><path d="M4 22h16"/><path d="M10 14.66V17c0 .55-.47.98-.97 1.21C7.85 18.75 7 20.24 7 22"/><path d="M14 14.66V17c0 .55.47.98.97 1.21C16.15 18.75 17 20.24 17 22"/><path d="M18 2H6v7a6 6 0 0 0 12 0V2Z"/>',
    settings: '<path d="M9.671 4.136a2.34 2.34 0 0 1 4.659 0 2.34 2.34 0 0 0 3.319 1.915 2.34 2.34 0 0 1 2.33 4.033 2.34 2.34 0 0 0 0 3.831 2.34 2.34 0 0 1-2.33 4.033 2.34 2.34 0 0 0-3.319 1.915 2.34 2.34 0 0 1-4.659 0 2.34 2.34 0 0 0-3.32-1.915 2.34 2.34 0 0 1-2.33-4.033 2.34 2.34 0 0 0 0-3.831A2.34 2.34 0 0 1 6.35 6.051a2.34 2.34 0 0 0 3.319-1.915"/><circle cx="12" cy="12" r="3"/>',
    coins: '<path d="M13.744 17.736a6 6 0 1 1-7.48-7.48"/><path d="M15 6h1v4"/><path d="m6.134 14.768.866-.5 2 3.464"/><circle cx="16" cy="8" r="6"/>',
    "layout-grid": '<rect width="7" height="7" x="3" y="3" rx="1"/><rect width="7" height="7" x="14" y="3" rx="1"/><rect width="7" height="7" x="14" y="14" rx="1"/><rect width="7" height="7" x="3" y="14" rx="1"/>',
    users: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>',
    bot: '<path d="M12 8V4H8"/><rect width="16" height="12" x="4" y="8" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/>',
    swords: '<polyline points="14.5 17.5 3 6 3 3 6 3 17.5 14.5"/><line x1="13" x2="19" y1="19" y2="13"/><line x1="16" x2="20" y1="16" y2="20"/><line x1="19" x2="21" y1="21" y2="19"/><polyline points="14.5 6.5 18 3 21 3 21 6 17.5 9.5"/><line x1="5" x2="9" y1="14" y2="18"/><line x1="7" x2="4" y1="17" y2="20"/><line x1="3" x2="5" y1="19" y2="21"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    "arrow-left": '<path d="m12 19-7-7 7-7"/><path d="M19 12H5"/>',
    "log-out": '<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" x2="9" y1="12" y2="12"/>',
    "log-in": '<path d="M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4"/><polyline points="10 17 15 12 10 7"/><line x1="15" x2="3" y1="12" y2="12"/>',
    maximize: '<path d="M8 3H5a2 2 0 0 0-2 2v3"/><path d="M21 8V5a2 2 0 0 0-2-2h-3"/><path d="M3 16v3a2 2 0 0 0 2 2h3"/><path d="M16 21h3a2 2 0 0 0 2-2v-3"/>',
    minimize: '<path d="M8 3v3a2 2 0 0 1-2 2H3"/><path d="M21 8h-3a2 2 0 0 1-2-2V3"/><path d="M3 16h3a2 2 0 0 1 2 2v3"/><path d="M16 21v-3a2 2 0 0 1 2-2h3"/>',
    share: '<path d="M12 2v13"/><path d="m16 6-4-4-4 4"/><path d="M4 12v8a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8"/>',
    "square-plus": '<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M8 12h8"/><path d="M12 8v8"/>',
    smartphone: '<rect width="14" height="20" x="5" y="2" rx="2" ry="2"/><path d="M12 18h.01"/>',
    "rotate-cw": '<path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/>',
    copy: '<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>',
    loader: '<path d="M21 12a9 9 0 1 1-6.219-8.56"/>',
    hourglass: '<path d="M5 22h14"/><path d="M5 2h14"/><path d="M17 22v-4.172a2 2 0 0 0-.586-1.414L12 12l-4.414 4.414A2 2 0 0 0 7 17.828V22"/><path d="M7 2v4.172a2 2 0 0 0 .586 1.414L12 12l4.414-4.414A2 2 0 0 0 17 6.172V2"/>',
    ticket: '<path d="M2 9a3 3 0 0 1 0 6v2a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-2a3 3 0 0 1 0-6V7a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2Z"/><path d="M13 5v2"/><path d="M13 17v2"/><path d="M13 11v2"/>',
    flag: '<path d="M4 15s1-1 4-1 5 2 8 2 4-1 4-1V3s-1 1-4 1-5-2-8-2-4 1-4 1z"/><line x1="4" x2="4" y1="22" y2="15"/>',
    "chevron-left": '<path d="m15 18-6-6 6-6"/>',
    "chevron-right": '<path d="m9 18 6-6-6-6"/>',
    "chevrons-left": '<path d="m11 17-5-5 5-5"/><path d="m18 17-5-5 5-5"/>',
    "chevrons-right": '<path d="m6 17 5-5-5-5"/><path d="m13 17 5-5-5-5"/>',
    "chevron-down": '<path d="m6 9 6 6 6-6"/>',
    languages: '<path d="m5 8 6 6"/><path d="m4 14 6-6 2-3"/><path d="M2 5h12"/><path d="M7 2h1"/><path d="m22 22-5-10-5 10"/><path d="M14 18h6"/>',
    "wifi-off": '<path d="M12 20h.01"/><path d="M8.5 16.429a5 5 0 0 1 7 0"/><path d="M5 12.859a10 10 0 0 1 5.17-2.69"/><path d="M19 12.859a10 10 0 0 0-2.007-1.523"/><path d="M2 8.82a15 15 0 0 1 4.177-2.643"/><path d="M22 8.82a15 15 0 0 0-11.288-3.764"/><path d="m2 2 20 20"/>',
    alert: '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    timer: '<line x1="10" x2="14" y1="2" y2="2"/><line x1="12" x2="15" y1="14" y2="11"/><circle cx="12" cy="14" r="8"/>',
    lock: '<rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    play: '<polygon points="6 3 20 12 6 21 6 3"/>',
    eye: '<path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/>',
    "user-x": '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><line x1="17" x2="22" y1="8" y2="13"/><line x1="22" x2="17" y1="8" y2="13"/>',
    plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
    pencil: '<path d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z"/>'
  };
  function icon(el) {
    var name = el.getAttribute("data-icon");
    var cls = el.getAttribute("class") || "h-5 w-5";
    var span = document.createElement("span");
    span.innerHTML = '<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" ' +
      'stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-' + name +
      " " + cls + '" aria-hidden="true">' + (P[name] || "") + "</svg>";
    el.replaceWith(span.firstChild);
  }

  // Bàn cờ giữ chỗ: UI thật vẽ bằng canvas Phaser (SPEC-0012 §Màn chơi).
  function board(el) {
    var n = 15, cell = 30, pad = 18, size = n * cell + pad * 2, stones = {};
    (el.getAttribute("data-svg-board") || "").split(";").filter(Boolean).forEach(function (s) {
      var p = s.split(","); stones[p[0] + "," + p[1]] = p[2];
    });
    var hover = el.getAttribute("data-hover"), preview = el.getAttribute("data-preview") || "X";
    var s = '<svg viewBox="0 0 ' + size + " " + size + '" class="h-full w-full drop-shadow-[0_10px_18px_rgba(0,0,0,.55)]" role="img" aria-label="Bàn cờ (giữ chỗ canvas Phaser)">';
    s += '<rect x="0" y="0" width="' + size + '" height="' + size + '" rx="14" fill="#8a5a2b"/>';
    s += '<rect x="6" y="6" width="' + (size - 12) + '" height="' + (size - 12) + '" rx="10" fill="#e9cf9b"/>';
    for (var y = 0; y < n; y++) for (var x = 0; x < n; x++) {
      var st = stones[x + "," + y] || "", side = st.charAt(0), flag = st.charAt(1);
      var cx = pad + x * cell, cy = pad + y * cell;
      var fill = flag === "w" ? "#7fd8a6" : flag === "l" ? "#f6d77a" : (x + y) % 2 ? "#e6c993" : "#ead2a2";
      s += '<rect x="' + cx + '" y="' + cy + '" width="' + cell + '" height="' + cell + '" fill="' + fill + '" stroke="#b08654" stroke-width="1"/>';
      var mx = cx + cell / 2, my = cy + cell / 2;
      if (side === "X") s += '<g stroke="#183257" stroke-width="4.5" stroke-linecap="round"><line x1="' + (mx - 8) + '" y1="' + (my - 8) + '" x2="' + (mx + 8) + '" y2="' + (my + 8) + '"/><line x1="' + (mx + 8) + '" y1="' + (my - 8) + '" x2="' + (mx - 8) + '" y2="' + (my + 8) + '"/></g>';
      if (side === "O") s += '<circle cx="' + mx + '" cy="' + my + '" r="9" fill="none" stroke="#c62a2a" stroke-width="4.5"/>';
    }
    if (hover) {
      var h = hover.split(","), hx = pad + (+h[0]) * cell, hy = pad + (+h[1]) * cell;
      s += '<rect x="' + hx + '" y="' + hy + '" width="' + cell + '" height="' + cell + '" fill="#ffffff" fill-opacity=".35" stroke="#ffffff" stroke-width="2"/>';
      var px = hx + cell / 2, py = hy + cell / 2;
      s += preview === "O"
        ? '<circle cx="' + px + '" cy="' + py + '" r="9" fill="none" stroke="#c62a2a" stroke-opacity=".45" stroke-width="4.5"/>'
        : '<g stroke="#183257" stroke-opacity=".45" stroke-width="4.5" stroke-linecap="round"><line x1="' + (px - 8) + '" y1="' + (py - 8) + '" x2="' + (px + 8) + '" y2="' + (py + 8) + '"/><line x1="' + (px + 8) + '" y1="' + (py - 8) + '" x2="' + (px - 8) + '" y2="' + (py + 8) + '"/></g>';
    }
    s += "</svg>";
    el.innerHTML = s;
  }

  function fit(stage) {
    var k = Math.min(window.innerWidth / W, window.innerHeight / H);
    stage.style.transform = "scale(" + k + ")";
  }

  // Thông báo xoay ngang: đang toàn màn hình nhưng thiết bị cảm ứng cầm dọc (khóa hướng không được).
  function rotateNotice(force) {
    var old = document.querySelector(".rotate-notice");
    if (old) old.remove();
    var d = document.createElement("div");
    d.className = "rotate-notice items-center justify-center bg-[#07110d] p-8 text-center text-[#f5f1e8]";
    if (force) d.setAttribute("data-force", "");
    d.setAttribute("role", "alertdialog");
    d.setAttribute("aria-label", "Xoay ngang thiết bị");
    d.innerHTML =
      '<div class="flex max-w-xs flex-col items-center gap-5">' +
      '<span class="caro-tilt inline-flex h-24 w-24 items-center justify-center rounded-3xl bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-300/30"><i data-icon="smartphone" class="h-14 w-14"></i></span>' +
      '<p class="text-xl font-black">Xoay ngang điện thoại để chơi</p>' +
      '<p class="text-sm text-white/70">Cờ Caro chỉ hiển thị ở khung ngang. Xoay thiết bị (và tắt khóa xoay nếu đang bật) để tiếp tục.</p>' +
      "</div>";
    document.body.appendChild(d);
    d.querySelectorAll("[data-icon]").forEach(icon);
  }

  // Màn chắn toàn màn hình (SPEC-0012 §Toàn màn hình bắt buộc). Prototype chỉ hiện khi trạng thái ép bằng
  // [data-force-fullscreen="desktop|phone|match|iphone"]; UI thật hiện mỗi khi trang không ở chế độ toàn màn hình
  // (mở từ "Thêm vào Màn hình chính" được coi như toàn màn hình; Safari iPhone thường → hướng dẫn "iphone").
  function fullscreenGate(kind) {
    var old = document.querySelector(".fs-gate");
    if (old) old.remove();
    if (!kind) return;
    var d = document.createElement("div");
    d.className = "fs-gate fixed inset-0 z-[9100] flex items-center justify-center bg-[#07110d]/95 p-8 text-center text-[#f5f1e8]";
    d.setAttribute("role", "alertdialog");
    if (kind === "iphone") {
      var step = function (n, ic, text) {
        return '<li class="flex items-center gap-3 rounded-xl bg-white/5 px-3 py-2 text-left text-sm ring-1 ring-white/10">' +
          '<span class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-sky-500/20 text-xs font-black text-sky-200">' + n + "</span>" +
          '<span class="flex-1">' + text + '</span><i data-icon="' + ic + '" class="h-5 w-5 text-sky-300"></i></li>';
      };
      d.className = "fs-gate ios-gate";
      d.setAttribute("aria-label", "Thêm Cờ Caro vào Màn hình chính để chơi");
      d.innerHTML =
        '<div class="ios-gate-in">' +
        '<div class="ios-gate-head">' +
        '<span class="ios-gate-icon inline-flex shrink-0 items-center justify-center rounded-2xl bg-sky-500/15 text-sky-300 ring-1 ring-sky-300/30"><i data-icon="square-plus"></i></span>' +
        '<p class="text-lg font-black leading-tight">Thêm Cờ Caro vào Màn hình chính để chơi</p>' +
        '<p class="text-sm leading-snug text-white/70">Safari trên iPhone không bật được toàn màn hình cho trang web. Mở Cờ Caro từ Màn hình chính để chơi toàn màn hình.</p>' +
        "</div>" +
        '<div class="ios-gate-steps">' +
        '<ol class="m-0 flex w-full list-none flex-col gap-2 p-0">' +
        step(1, "share", "Bấm nút Chia sẻ của Safari") +
        step(2, "square-plus", "Chọn “Thêm vào MH chính”") +
        step(3, "smartphone", "Mở Cờ Caro từ biểu tượng trên màn hình chính") +
        "</ol>" +
        '<a href="../SPEC-0003-extension-apps/home.html" class="text-sm font-bold text-white/60 underline">Về trang chủ Plexo</a>' +
        "</div></div>";
      document.body.appendChild(d);
      d.querySelectorAll("[data-icon]").forEach(icon);
      return;
    }
    d.setAttribute("aria-label", "Bật toàn màn hình để chơi");
    var sub = kind === "phone"
      ? "Cờ Caro chơi ở chế độ toàn màn hình, khung ngang. Bấm nút bên dưới rồi cầm ngang điện thoại."
      : "Cờ Caro chơi ở chế độ toàn màn hình. Bấm nút bên dưới để tiếp tục.";
    var note = kind === "match"
      ? '<p class="rounded-xl bg-amber-500/15 px-3 py-2 text-xs font-semibold text-amber-100 ring-1 ring-amber-300/30">Bạn vừa thoát toàn màn hình. Trận vẫn tiếp tục và đồng hồ lượt vẫn chạy.</p>'
      : "";
    d.innerHTML =
      '<div class="flex max-w-sm flex-col items-center gap-5">' +
      '<span class="inline-flex h-24 w-24 items-center justify-center rounded-3xl bg-sky-500/15 text-sky-300 ring-1 ring-sky-300/30"><i data-icon="' + (kind === "phone" ? "smartphone" : "maximize") + '" class="h-14 w-14"></i></span>' +
      '<p class="text-xl font-black">Bật toàn màn hình để chơi</p>' +
      '<p class="text-sm text-white/70">' + sub + "</p>" + note +
      '<button type="button" class="inline-flex items-center gap-2 rounded-2xl bg-gradient-to-b from-emerald-400 to-emerald-700 px-6 py-3 text-lg font-black shadow-[0_5px_0_#064e3b]"><i data-icon="maximize" class="h-5 w-5"></i>Bật toàn màn hình</button>' +
      '<a href="../SPEC-0003-extension-apps/home.html" class="text-sm font-bold text-white/60 underline">Về trang chủ Plexo</a>' +
      "</div>";
    document.body.appendChild(d);
    d.querySelectorAll("[data-icon]").forEach(icon);
  }

  // Mờ dần mép trên / dưới của danh sách cuộn khi còn nội dung phía đó.
  function fade(el) {
    var top = el.scrollTop > 1;
    var bottom = el.scrollTop + el.clientHeight < el.scrollHeight - 1;
    var v = top && bottom ? "both" : top ? "top" : bottom ? "bottom" : "";
    if (v) el.setAttribute("data-fade", v); else el.removeAttribute("data-fade");
  }
  function scrollers(root) {
    root.querySelectorAll("[data-stage] .overflow-y-auto, [data-stage] .overflow-auto, [data-stage] .overflow-y-scroll").forEach(function (el) {
      el.classList.add("caro-scroll");
      fade(el);
    });
  }
  document.addEventListener("scroll", function (e) {
    if (e.target && e.target.classList && e.target.classList.contains("caro-scroll")) fade(e.target);
  }, true);

  function process(root) {
    var guard = 0, inc;
    while ((inc = root.querySelector("[data-include]")) && guard++ < 200) {
      var t = document.querySelector('template[data-part="' + inc.getAttribute("data-include") + '"]');
      var frag = t ? t.content.cloneNode(true) : document.createTextNode("");
      inc.replaceWith(frag);
    }
    root.querySelectorAll("[data-icon]").forEach(icon);
    root.querySelectorAll("[data-svg-board]").forEach(board);
    root.querySelectorAll("[data-stage]").forEach(function (stage) {
      if (!stage.parentElement.classList.contains("stage-viewport")) {
        var vp = document.createElement("div");
        vp.className = "stage-viewport";
        stage.parentNode.insertBefore(vp, stage);
        vp.appendChild(stage);
      }
      fit(stage);
    });
    scrollers(document);
    setTimeout(function () { scrollers(document); }, 300); // chờ Tailwind CDN dựng xong kiểu
    rotateNotice(!!root.querySelector("[data-force-rotate]"));
    var fs = root.querySelector("[data-force-fullscreen]");
    fullscreenGate(fs ? fs.getAttribute("data-force-fullscreen") : "");
  }

  window.addEventListener("resize", function () { document.querySelectorAll("[data-stage]").forEach(fit); scrollers(document); });
  function start() {
    var root = document.getElementById("proto-root");
    if (!root) { setTimeout(start, 20); return; }
    var obs = new MutationObserver(function () {
      obs.disconnect();
      process(root);
      obs.observe(root, { childList: true });
    });
    process(root);
    obs.observe(root, { childList: true });
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start); else start();
})();
