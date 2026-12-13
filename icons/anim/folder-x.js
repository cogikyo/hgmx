import { animate, τmax } from "../motion.js";

export default function (el) {
  const folder = el.querySelector("g");
  animate(folder, { rotate: [0, -5, 5, -2.5, 0] }, { duration: τmax });

  const bars = el.querySelectorAll('path[d^="m9.5"], path[d^="m14.5"]');
  animate(bars, { scale: [1, 0.84, 1.16, 1], rotate: [0, 180] }, { duration: 0.3 });
}
