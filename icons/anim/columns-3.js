import { animate, τmax } from "../motion.js";

export default function (el) {
  const left = el.querySelector('path[d="M9 3v18"]');
  animate(left, { translateX: [0, -1.5, 0.5, 0] }, { duration: τmax });

  const right = el.querySelector('path[d="M15 3v18"]');
  animate(right, { translateX: [0, 1.5, -0.5, 0] }, { duration: τmax });

  const [leftFill, mid, rightFill] = el.querySelectorAll('path[stroke="none"]');
  animate([leftFill, rightFill], { scaleX: [1, 0.71, 1.1, 1] }, { duration: τmax });

  animate(mid, { scaleX: [1, 1.66, 0.78, 1] }, { duration: τmax });
}
