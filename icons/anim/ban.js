import { animate, τmax } from "../motion.js";

export default function (el) {
  const sign = el.querySelector("g");
  animate(sign, { translateX: [0, -2.2, 2.2, -1.2, 0], rotate: [0, -6, 6, -3, 0] }, { duration: τmax });
}
