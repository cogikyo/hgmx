import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const tile = el.querySelector("g");
  animate(tile, { scale: [1, 0.9, 1.07, 1] }, { duration: τmax });

  const tick = el.querySelector('path:not([stroke="none"])');
  animate(tick, { scale: [1, 1.28, 0.94, 1] }, { duration: τmid, delay: τmin });
}
