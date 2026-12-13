import { animate, τmax } from "../motion.js";

export default function (el) {
  const book = el.querySelector("g");
  animate(book, { translateY: [0, -1.4, 0.4, 0], rotate: [0, -3, 1, 0] }, { duration: τmax });
}
