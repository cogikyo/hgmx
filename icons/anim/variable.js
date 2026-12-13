import { animate, τmax } from "../motion.js";

export default function (el) {
  const left = el.querySelector('path[d^="M8 21"]');
  animate(left, { translateX: [0, -1.2, 0.3, 0] }, { duration: τmax });

  const right = el.querySelector('path[d^="M16 3"]');
  animate(right, { translateX: [0, 1.2, -0.3, 0] }, { duration: τmax });

  const x = el.querySelectorAll("line");
  animate(x, { scale: [1, 0.82, 1.14, 1], rotate: [0, 180] }, { duration: 0.3 });
}
