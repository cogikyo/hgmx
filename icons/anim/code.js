import { animate, τmax } from "../motion.js";

export default function (el) {
  const right = el.querySelector('path[d^="m16 18"]');
  animate(right, { translateX: [0, 2.4, -0.8, 0] }, { duration: τmax });

  const left = el.querySelector('path[d^="m8 6"]');
  animate(left, { translateX: [0, -2.4, 0.8, 0] }, { duration: τmax });
}
