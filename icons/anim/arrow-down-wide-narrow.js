import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const arrow = el.querySelector("g");
  animate(arrow, { translateY: [0, 2.5, -0.4, 0] }, { duration: τmax });

  const bars = el.querySelectorAll(":scope > path");
  animate(bars, { scaleX: [1, 0.72, 1.12, 1] }, { duration: 0.3, delay: stagger(0.06) });
}
