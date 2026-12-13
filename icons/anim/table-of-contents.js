import { animate, stagger, τmin } from "../motion.js";

export default function (el) {
  const lines = el.querySelectorAll('path[d$="H3"]');
  animate(lines, { scaleX: [1, 0.72, 1.08, 1] }, { duration: 0.3, delay: stagger(0.06) });

  const pages = el.querySelectorAll('path[d$="h.01"]');
  animate(pages, { scale: [1, 1.55, 0.9, 1] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
