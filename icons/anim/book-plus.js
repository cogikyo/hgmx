import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const book = el.querySelector("g");
  animate(book, { scale: [1, 0.9, 1.1, 1] }, { duration: τmax });

  const plus = el.querySelectorAll('path[d="M12 7v6"], path[d="M9 10h6"]');
  animate(plus, { scale: [1, 0.84, 1.18, 1], rotate: [0, 180] }, { duration: τmid, delay: τmin });
}
