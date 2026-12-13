import { animate, stagger, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const board = el.querySelector("g");
  animate(board, { translateY: [0, 1.2, -0.4, 0], scale: [1, 0.96, 1.03, 1] }, { duration: τmax });

  const keys = el.querySelectorAll('path[d$="h.01"]');
  animate(keys, { scale: [1, 1.55, 0.85, 1] }, { duration: 0.3, delay: stagger(0.03) });

  const space = el.querySelector('path[d="M7 16h10"]');
  animate(space, { translateY: [0, 1, 0] }, { duration: τmin, delay: τmid });
}
