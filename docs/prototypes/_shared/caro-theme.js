/*
 * Bản sắc riêng của plexo-caro-game-ui (Phase 2 · M2, phương án C · Đấu trường). Nạp SAU proto.js.
 * FE: biến màu đưa vào src/app/globals.css, màu ink-x / ink-o / wood / rail vào tailwind.config.ts.
 * - Tông đá xám ấm + xanh lục (primary); bàn cờ gỗ; quân X xanh đậm (tối: trắng ngà), quân O đỏ.
 */
(function () {
  var color = function (n) { return "hsl(var(--" + n + ") / <alpha-value>)"; };
  var c = tailwind.config.theme.extend.colors;
  c["ink-x"] = color("ink-x");
  c["ink-o"] = color("ink-o");
  c.wood = { DEFAULT: color("wood"), line: color("wood-line") };
  c.rail = color("rail");

  var css = document.createElement("style");
  css.textContent =
    "html:root{--background:40 20% 97%;--foreground:24 12% 12%;--muted:40 14% 92%;--muted-foreground:24 6% 42%;" +
    "--border:30 12% 86%;--primary:152 62% 34%;--primary-foreground:0 0% 100%;--destructive:0 72% 48%;--destructive-foreground:0 0% 100%;" +
    "--ink-x:215 55% 22%;--ink-o:0 70% 46%;--wood:38 60% 82%;--wood-line:30 35% 55%;--rail:30 10% 94%}" +
    "html:root.dark{--background:24 8% 9%;--foreground:40 15% 92%;--muted:24 6% 15%;--muted-foreground:30 6% 62%;" +
    "--border:24 6% 21%;--primary:152 55% 45%;--primary-foreground:24 10% 8%;--destructive:0 70% 58%;--destructive-foreground:0 0% 100%;" +
    "--ink-x:210 30% 92%;--ink-o:0 80% 66%;--wood:30 25% 22%;--wood-line:30 20% 36%;--rail:24 8% 7%}";
  document.head.appendChild(css);
})();
