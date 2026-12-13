import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const bar = el.querySelector('path[d^="M4 7"]');
  animate(bar, { scaleX: [1, 1.18, 0.94, 1], translateY: [0, -1.6, 0.4, 0] }, { duration: τmax });

  const stem = el.querySelector('path[d="M12 4v16"]');
  animate(stem, { scaleY: [1, 1.1, 0.975, 1] }, { duration: τmax });

  const foot = el.querySelector('path[d="M9 20h6"]');
  animate(foot, { scaleX: [1, 1.32, 0.92, 1] }, { duration: τmid, delay: τmin });
}
