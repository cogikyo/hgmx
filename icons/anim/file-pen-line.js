import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g.page");
  animate(page, { translateY: [0, 0.8, -0.3, 0] }, { duration: τmax });

  const pen = el.querySelector('path[d^="M14.364"]');
  animate(pen, { rotate: [0, 8, -2, 0] }, { duration: τmax });

  const line = el.querySelector('path[d="M8 18h1"]');
  animate(line, { scaleX: [1, 1.35, 0.9, 1] }, { duration: τmid, delay: τmin });
}
