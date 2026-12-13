import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const wrap = el.querySelector("g");
  animate(wrap, { translateX: [0, 1.4, -1.6, 0.4, 0] }, { duration: τmax });

  const head = el.querySelector('path[d^="m16 16"]');
  animate(head, { scale: [1, 1.25, 0.94, 1] }, { duration: τmid, delay: τmin });

  const bottom = el.querySelector('path[d="M3 19h6"]');
  animate(bottom, { translateX: [0, -1.2, 0.3, 0] }, { duration: τmid, delay: τmin });
}
