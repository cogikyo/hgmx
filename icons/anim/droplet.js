import { animate, τmax } from "../motion.js";

export default function (el) {
  const drop = el.querySelector("path");
  animate(drop, { translateY: [0, -1.6, 0, 0], scaleY: [1, 1.08, 0.86, 1], scaleX: [1, 0.92, 1.12, 1] }, { duration: τmax });
}
