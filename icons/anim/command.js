import { animate, τmax } from "../motion.js";

export default function (el) {
  const key = el.querySelector("path");
  animate(key, { rotate: [0, 180], scale: [1, 0.84, 1.08, 1] }, { duration: τmax });
}
