import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const right = el.querySelector('path[d^="m18 16"]');
  animate(right, { translateX: [0, 2.2, -0.6, 0] }, { duration: τmax });

  const left = el.querySelector('path[d^="m6 8"]');
  animate(left, { translateX: [0, -2.2, 0.6, 0] }, { duration: τmax });

  const slash = el.querySelector('path[d^="m14.5"]');
  animate(slash, { rotate: [0, -10, 6, 0], scale: [1, 1.12, 0.96, 1] }, { duration: τmid, delay: τmin });
}
