import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const board = el.querySelector("g");
  animate(board, { rotate: [0, -5, 3, 0] }, { duration: τmax });

  const bullets = el.querySelectorAll('path[d$="h.01"]');
  animate(bullets, { scale: [1, 1.55, 1] }, { duration: 0.3, delay: stagger(0.06) });

  const lines = el.querySelectorAll('path[d$="h4"]');
  animate(lines, { translateX: [0, 1.6, -0.4, 0] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
