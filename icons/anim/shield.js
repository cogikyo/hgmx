import { animate, τmax } from "../motion.js";

export default function (el) {
  const shield = el.querySelector("path");
  animate(shield, { translateY: [0, -2.4, 0.6, 0], scale: [1, 1.08, 0.96, 1] }, { duration: τmax });
}
