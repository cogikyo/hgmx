import { animate, τmax } from "../motion.js";

export default function (el) {
  const column = el.querySelector('path[d="M15 3v18"]');
  animate(column, { translateX: [0, -2, 0.6, 0] }, { duration: τmax });

  const [left, right] = el.querySelectorAll('path[stroke="none"]');
  animate(left, { scaleX: [1, 0.82, 1.05, 1] }, { duration: τmax });

  animate(right, { scaleX: [1, 1.38, 0.88, 1] }, { duration: τmax });
}
