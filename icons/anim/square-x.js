import { animate, τmax } from "../motion.js";

export default function (el) {
  const tile = el.querySelector("g");
  animate(tile, { rotate: [0, -6, 6, -2.5, 0] }, { duration: τmax });

  const bars = el.querySelectorAll('path:not([stroke="none"])');
  animate(bars, { scale: [1, 0.84, 1.16, 1], rotate: [0, 180] }, { duration: 0.3 });
}
