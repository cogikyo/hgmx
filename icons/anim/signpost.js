import { animate, τmax } from "../motion.js";

export default function (el) {
  const sign = el.querySelector('path[d^="M2.354"]');
  animate(sign, { translateX: [0, -2.5, 2.5, -1, 0], rotate: [0, -4, 4, -1.5, 0] }, { duration: τmax });
}
