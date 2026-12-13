import { animate, τmax } from "../motion.js";

export default function (el) {
  const shield = el.querySelector("g");
  animate(shield, { translateX: [0, -2.2, 2.2, -1.2, 0], rotate: [0, -5, 5, -2, 0] }, { duration: τmax });
}
