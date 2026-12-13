import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g");
  animate(page, { translateY: [0, -1.4, 0.4, 0], scale: [1, 1.05, 0.97, 1] }, { duration: τmax });

  const open = el.querySelector('path[d^="M10 12.5"]');
  animate(open, { translateX: [0, -1.8, 0.5, 0] }, { duration: τmid, delay: τmin });

  const close = el.querySelector('path[d^="m14 12.5"]');
  animate(close, { translateX: [0, 1.8, -0.5, 0] }, { duration: τmid, delay: τmin });
}
