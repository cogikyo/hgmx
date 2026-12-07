import { animate, stagger, τmid, τmin } from "../motion.js";

export default function (el) {
  const bars = el.querySelectorAll('path:not([stroke="none"])');
  animate(bars, { scale: [0, 1.25, 1], rotate: [0, 180] }, { duration: τmid, delay: stagger(τmin) });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { scale: [0, 1.25, 1], rotate: [0, 180] }, { duration: τmid });
}
