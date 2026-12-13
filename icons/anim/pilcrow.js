import { animate, τmax } from "../motion.js";

export default function (el) {
  const mark = el.querySelector("g");
  animate(mark, { scaleY: [1, 0.86, 1.08, 1], scaleX: [1, 1.08, 0.96, 1], translateY: [0, -1, 0.3, 0] }, { duration: τmax });
}
