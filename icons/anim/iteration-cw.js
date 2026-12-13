import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const arrow = el.querySelector("g");
  animate(arrow, { rotate: [0, 32, -10, 0] }, { duration: τmax });

  const head = el.querySelector('path[d^="m8 22"]');
  animate(head, { scale: [1, 1.22, 1] }, { duration: τmin, delay: τmid });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { rotate: [0, 32, -10, 0], scale: [1, 0.94, 1.04, 1] }, { duration: τmax });
}
