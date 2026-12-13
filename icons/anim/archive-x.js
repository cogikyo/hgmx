import { animate, τmax } from "../motion.js";

export default function (el) {
  const lid = el.querySelector("rect");
  animate(lid, { translateY: [0, -2, 0.4, 0] }, { duration: τmax });

  const box = el.querySelector("g.box");
  animate(box, { rotate: [0, -4.5, 4.5, -2, 0] }, { duration: τmax });

  const bars = el.querySelectorAll('path[d^="m9.5"]');
  animate(bars, { scale: [1, 0.84, 1.16, 1], rotate: [0, 180] }, { duration: 0.3 });
}
