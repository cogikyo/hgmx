import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g");
  animate(page, { rotate: [0, -6, 6, -3, 0] }, { duration: τmax });

  const bars = el.querySelectorAll('path[d^="m14.5"], path[d^="m9.5"]');
  animate(bars, { scale: [1, 0.84, 1.16, 1], rotate: [0, 180] }, { duration: 0.3, delay: stagger(0.06) });
}
