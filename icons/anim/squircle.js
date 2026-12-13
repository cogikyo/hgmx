import { animate, τmax } from "../motion.js";

export default function (el) {
  const shape = el.querySelector("path");
  animate(shape, { scaleX: [1, 0.88, 1.1, 0.97, 1], scaleY: [1, 1.1, 0.9, 1.03, 1], rotate: [0, -12, 8, -3, 0] }, { duration: τmax });
}
