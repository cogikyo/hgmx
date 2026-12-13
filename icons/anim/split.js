import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const left = el.querySelector("g.left");
  animate(left, { rotate: [0, -7, 2, 0] }, { duration: τmax });

  const right = el.querySelector("g.right");
  animate(right, { translateX: [0, 1.8, -0.5, 0], translateY: [0, -1.8, 0.5, 0] }, { duration: τmid, delay: τmin });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { scaleX: [1, 1.12, 0.95, 1], scaleY: [1, 0.94, 1.03, 1] }, { duration: τmax });
}
