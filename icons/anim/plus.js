import { animate, τmax } from "../motion.js";

export default function (el) {
  const bars = el.querySelectorAll('path:not([stroke="none"])');
  animate(bars, { scale: [1, 0.84, 1.18, 1], rotate: [0, 180] }, { duration: τmax });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { scale: [1, 0.84, 1.18, 1], rotate: [0, 180] }, { duration: τmax });
}
