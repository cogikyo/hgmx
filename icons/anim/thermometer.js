import { animate, τmax } from "../motion.js";

export default function (el) {
  const glass = el.querySelector("path");
  animate(glass, { scaleY: [1, 1.15, 0.94, 1], scaleX: [1, 0.92, 1.04, 1] }, { duration: τmax });
}
