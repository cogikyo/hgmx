import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const shield = el.querySelector("g");
  animate(shield, { rotate: [0, -10, 8, -4, 0] }, { duration: τmax });

  const mark = el.querySelector("g g");
  animate(mark, { rotate: [0, -10, 8, -4, 0] }, { duration: τmid, delay: τmin });

  const dot = el.querySelector('path[d^="M12 16"]');
  animate(dot, { scale: [1, 1.45, 0.9, 1] }, { duration: τmin, delay: τmid });
}
