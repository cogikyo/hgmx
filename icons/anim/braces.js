import { animate, τmax } from "../motion.js";

export default function (el) {
  const left = el.querySelector('path[d^="M8 3"]');
  animate(left, { translateX: [0, -2, 0.8, 0], scaleY: [1, 1.08, 0.96, 1] }, { duration: τmax });

  const right = el.querySelector('path[d^="M16 21"]');
  animate(right, { translateX: [0, 2, -0.8, 0], scaleY: [1, 1.08, 0.96, 1] }, { duration: τmax });
}
