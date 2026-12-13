import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const arrow = el.querySelector("g");
  animate(arrow, { rotate: [0, -28, 8, 0] }, { duration: τmax });

  const head = el.querySelector('path[d^="M9 14"]');
  animate(head, { scale: [1, 1.25, 1] }, { duration: τmin, delay: τmid });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { rotate: [0, -28, 8, 0] }, { duration: τmax });
}
