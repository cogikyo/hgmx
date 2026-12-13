import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const bell = el.querySelector("g");
  animate(bell, { rotate: [0, -4, 3, -1, 0] }, { duration: τmax });

  const slash = el.querySelector('path[d^="m2 2"]');
  animate(slash, { scale: [1, 1.08, 0.96, 1] }, { duration: τmid, delay: τmin });
}
