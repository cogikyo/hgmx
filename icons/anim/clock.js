import { animate, τmax } from "../motion.js";

export default function (el) {
  const hands = el.querySelectorAll("path");
  animate(hands, { rotate: [0, 360] }, { duration: τmax });
}
