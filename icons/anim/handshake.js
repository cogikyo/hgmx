import { animate, τmax } from "../motion.js";

export default function (el) {
  const hands = el.querySelector("g");
  animate(hands, { translateY: [0, 2, -2, 1, 0], rotate: [0, -3, 3, -1, 0] }, { duration: τmax });
}
