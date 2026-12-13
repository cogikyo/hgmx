import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const right = el.querySelector("g.right");
  animate(right, { translateX: [0, 3.5, -1, 0] }, { duration: τmid });

  const left = el.querySelector("g.left");
  animate(left, { translateX: [0, -3.5, 1, 0] }, { duration: τmid, delay: τmin });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { translateX: [0, 1.8, -1.8, 0] }, { duration: τmax });
}
