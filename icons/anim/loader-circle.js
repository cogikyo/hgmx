import { animate, τmax } from "../motion.js";

export default function (el) {
  const arc = el.querySelector("path");
  animate(arc, { rotate: [0, 720], scale: [1, 0.84, 1.08, 1] }, { duration: τmax });
}
