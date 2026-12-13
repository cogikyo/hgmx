import { animate, stagger, τmin } from "../motion.js";

export default function (el) {
  const bullets = el.querySelectorAll('path[d$="h.01"]');
  animate(bullets, { scale: [1, 1.55, 0.9, 1] }, { duration: 0.3, delay: stagger(0.06) });

  const lines = el.querySelectorAll('path[d$="h13"]');
  animate(lines, { translateX: [0, 2.2, -0.5, 0] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
