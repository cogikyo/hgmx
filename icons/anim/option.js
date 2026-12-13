import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const key = el.querySelector('path[d^="M3 3"]');
  animate(key, { translateX: [0, 1.6, -0.4, 0], scale: [1, 0.94, 1.04, 1] }, { duration: τmax });

  const alt = el.querySelector('path[d="M14 3h7"]');
  animate(alt, { translateX: [0, 2, -0.5, 0], scaleX: [1, 0.72, 1.12, 1] }, { duration: τmid, delay: τmin });
}
