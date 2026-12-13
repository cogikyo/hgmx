import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const ticks = el.querySelectorAll('path:not([stroke="none"])');
  animate(ticks, { scale: [1, 0.86, 1.18, 1], translateY: [0, 1.2, -1.2, 0] }, { duration: 0.3, delay: stagger(0.12) });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { scale: [1, 0.88, 1.12, 1], translateY: [0, 0.8, -0.8, 0] }, { duration: τmax });
}
