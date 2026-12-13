import { animate, τmax } from "../motion.js";

export default function (el) {
  const caret = el.querySelector("g");
  animate(caret, { scaleY: [1, 0.86, 1.1, 1], translateX: [0, 1.8, -0.4, 0] }, { duration: τmax });
}
