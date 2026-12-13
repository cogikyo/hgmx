import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const book = el.querySelector("g");
  animate(book, { translateY: [0, -2.2, 0.7, 0] }, { duration: τmax });

  const arrow = el.querySelectorAll('path[d="M12 13V7"], path[d^="m9 10"]');
  animate(arrow, { translateY: [0, -1.6, 0.4, 0] }, { duration: τmid, delay: τmin });
}
