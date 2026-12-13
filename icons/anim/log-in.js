import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const arrow = el.querySelector("g");
  animate(arrow, { translateX: [0, 2.5, -0.75, 0] }, { duration: τmax });

  const door = el.querySelector('path[d^="M15 3"]');
  animate(door, { translateX: [0, 1.2, 0] }, { duration: τmin, delay: τmid });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { translateX: [0, 2, -0.6, 0] }, { duration: τmax });
}
