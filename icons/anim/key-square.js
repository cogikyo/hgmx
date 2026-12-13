import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const key = el.querySelector("g");
  animate(key, { rotate: [0, -18, 12, -5, 0], scale: [1, 0.94, 1.05, 1] }, { duration: τmax });

  const slot = el.querySelector('path[d="m14 7 3 3"]');
  animate(slot, { scale: [1, 1.25, 0.95, 1] }, { duration: τmin, delay: τmid });
}
