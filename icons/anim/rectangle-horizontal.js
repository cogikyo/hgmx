import { animate, τmax } from "../motion.js";

export default function (el) {
  const shape = el.querySelector("rect");
  animate(shape, { scaleX: [1, 1.14, 0.94, 1], scaleY: [1, 0.88, 1.05, 1] }, { duration: τmax });
}
