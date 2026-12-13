import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const lines = el.querySelectorAll("path:not(g path)");
  animate(lines, { translateX: [0, -1.2, 0.3, 0] }, { duration: 0.3, delay: stagger(0.06) });

  const lens = el.querySelector("g");
  animate(lens, { translateX: [0, -1.4, 1.4, 0], translateY: [0, -2.6, -0.8, 0] }, { duration: τmax });
}
