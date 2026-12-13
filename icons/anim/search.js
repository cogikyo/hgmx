import { animate, τmax } from "../motion.js";

export default function (el) {
  const lens = el.querySelector("g");
  animate(lens, { scale: [1, 1.22, 1.14, 1] }, { duration: τmax });
  animate(lens, { translateX: [0, -2.6, 1.5, 0], translateY: [0, -2.2, -1, 0] }, { duration: τmax });
}
