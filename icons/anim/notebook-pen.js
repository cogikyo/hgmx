import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const book = el.querySelector("g.book");
  animate(book, { translateY: [0, 0.9, -0.3, 0] }, { duration: τmid, delay: τmin });

  const pen = el.querySelector('path[d^="M21.378"]');
  animate(pen, { rotate: [0, 8, -2, 0] }, { duration: τmax });
}
