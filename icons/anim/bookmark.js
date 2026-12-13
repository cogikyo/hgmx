import { animate, τmax } from "../motion.js";

export default function (el) {
  const ribbon = el.querySelector("g");
  animate(ribbon, { scaleY: [1, 1.18, 0.93, 1], scaleX: [1, 0.94, 1.04, 1] }, { duration: τmax });
}
