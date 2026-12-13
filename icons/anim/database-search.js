import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const lid = el.querySelector("ellipse");
  animate(lid, { translateY: [0, -1.5, 0.3, 0] }, { duration: τmid });

  const body = el.querySelectorAll('path[d^="M3 "], path[d^="M21"], path[stroke="none"]');
  animate(body, { translateY: [0, 0.6, -0.2, 0] }, { duration: τmid, delay: τmin });

  const lens = el.querySelector("g");
  animate(lens, { scale: [1, 1.08, 1.02, 1], translateX: [0, -0.5, 0.8, 0], translateY: [0, -0.7, -0.2, 0] }, { duration: τmax });
}
