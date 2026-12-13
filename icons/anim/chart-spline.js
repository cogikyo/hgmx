import { animate, τmax } from "../motion.js";

export default function (el) {
  const curve = el.querySelector("g");
  animate(curve, { scaleY: [1, 1.14, 0.84, 1], scaleX: [1, 0.96, 1.03, 1] }, { duration: τmax });
}
