import { animate, τmax } from "../motion.js";

export default function (el) {
  const tray = el.querySelectorAll("path, polyline");
  animate(tray, { translateY: [0, 2.4, -1, 0.3, 0], scaleX: [1, 1.08, 0.96, 1] }, { duration: τmax });
}
