import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const apple = el.querySelector("g");
  animate(apple, { scaleY: [1, 0.9, 1.07, 1], scaleX: [1, 1.06, 0.96, 1], rotate: [0, -6, 4, 0] }, { duration: τmax });

  const stem = el.querySelector('path[d^="M12 6.528"]');
  animate(stem, { rotate: [0, -22, 10, 0] }, { duration: τmid, delay: τmin });
}
