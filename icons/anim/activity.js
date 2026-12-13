import { animate, τmax } from "../motion.js";

export default function (el) {
  const trace = el.querySelector("path");
  animate(trace, { scaleY: [1, 1.28, 0.82, 1.12, 1], scaleX: [1, 0.96, 1.04, 1] }, { duration: τmax });
}
