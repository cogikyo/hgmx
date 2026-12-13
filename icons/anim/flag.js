import { animate, τmax } from "../motion.js";

export default function (el) {
  const flag = el.querySelector("g");
  animate(flag, { rotate: [0, -9, 6, -3, 0], scaleX: [1, 1.07, 0.95, 1.03, 1] }, { duration: τmax });
}
