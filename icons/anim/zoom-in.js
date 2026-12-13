import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const lens = el.querySelector("g.lens");
  animate(lens, { scale: [1, 0.86, 1.15, 1] }, { duration: τmax });

  const plus = el.querySelectorAll('g.plus, path[stroke="none"]');
  animate(plus, { rotate: [0, 180] }, { duration: τmid, delay: τmin });
}
