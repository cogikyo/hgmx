import { animate, τmax } from "../motion.js";

export default function (el) {
  const bolt = el.querySelector("path");
  animate(bolt, { scale: [1, 1.18, 0.92, 1.06, 1], translateX: [0, -1.6, 1, 0], translateY: [0, 1.4, -0.8, 0] }, { duration: τmax });
}
