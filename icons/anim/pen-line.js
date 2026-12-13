import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const pen = el.querySelector("g");
  animate(pen, { rotate: [0, -10, 5, 0], translateX: [0, 2, -0.5, 0] }, { duration: τmax });

  const line = el.querySelector('path[d^="M13 21"]');
  animate(line, { scaleX: [1, 0.55, 1.06, 1] }, { duration: τmid, delay: τmin });
}
