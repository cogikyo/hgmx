import { animate, τmax } from "../motion.js";

export default function (el) {
  const gear = el.querySelector("g");
  animate(gear, { rotate: [0, 360], scale: [1, 0.88, 1.08, 1] }, { duration: τmax });
}
