import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const book = el.querySelector("g");
  animate(book, { scale: [1, 0.92, 1.07, 1], translateY: [0, -1.4, 0.3, 0] }, { duration: τmax });

  const tick = el.querySelector('path[d^="m9 9.5"]');
  animate(tick, { scale: [1, 1.28, 0.94, 1] }, { duration: τmid, delay: τmin });
}
