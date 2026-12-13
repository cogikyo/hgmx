import { animate, τmax } from "../motion.js";

export default function (el) {
  const sprout = el.querySelector("g");
  animate(sprout, { scaleY: [1, 0.86, 1.12, 1], scaleX: [1, 1.06, 0.95, 1], rotate: [0, -6, 4, 0] }, { duration: τmax });
}
