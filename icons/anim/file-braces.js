import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g");
  animate(page, { scaleX: [1, 1.08, 0.96, 1], scaleY: [1, 0.94, 1.04, 1] }, { duration: τmax });

  const left = el.querySelector('path[d^="M10 12"]');
  animate(left, { translateX: [0, -1.6, 0.5, 0], scaleY: [1, 1.08, 0.96, 1] }, { duration: τmid, delay: τmin });

  const right = el.querySelector('path[d^="M14 18"]');
  animate(right, { translateX: [0, 1.6, -0.5, 0], scaleY: [1, 1.08, 0.96, 1] }, { duration: τmid, delay: τmin });
}
