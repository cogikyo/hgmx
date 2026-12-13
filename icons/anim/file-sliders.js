import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g");
  animate(page, { rotate: [0, -4, 3, 0], scaleX: [1, 1.08, 0.95, 1] }, { duration: τmax });

  const upper = el.querySelector('path[d="M10 11v2"]');
  animate(upper, { translateX: [0, 3, -1, 0] }, { duration: τmid, delay: τmin });

  const lower = el.querySelector('path[d="M14 16v2"]');
  animate(lower, { translateX: [0, -3, 1, 0] }, { duration: τmid, delay: τmin });
}
