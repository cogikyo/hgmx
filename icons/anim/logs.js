import { animate, stagger, τmin } from "../motion.js";

export default function (el) {
  const first = el.querySelectorAll('path[d^="M3 "]');
  animate(first, { scale: [1, 1.14, 0.9, 1] }, { duration: 0.3, delay: stagger(0.06) });

  const second = el.querySelectorAll('path[d^="M8 "]');
  animate(second, { scale: [1, 1.14, 0.9, 1] }, { duration: 0.3, delay: stagger(0.06) });

  const lines = el.querySelectorAll('path[d$="h8"]');
  animate(lines, { translateX: [0, 2.4, -0.5, 0] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
