import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const board = el.querySelector("g");
  animate(board, { scale: [1, 0.93, 1.07, 1] }, { duration: τmax });

  const tick = el.querySelector('path[d^="m9 14"]');
  animate(tick, { scale: [1, 1.28, 0.94, 1] }, { duration: τmid, delay: τmin });
}
