import { animate, τmax } from "../motion.js";

export default function (el) {
  const map = el.querySelector("g");
  animate(map, { scaleX: [1, 0.74, 1.1, 1], skewY: [0, -3, 2, 0] }, { duration: τmax });
}
