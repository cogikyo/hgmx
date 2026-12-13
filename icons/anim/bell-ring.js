import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const bell = el.querySelector("g");
  animate(bell, { rotate: [0, -18, 14, -8, 0] }, { duration: τmax });

  const clapper = el.querySelector('path[d^="M10.268"]');
  animate(clapper, { translateX: [0, 2, -2, 0] }, { duration: τmid, delay: τmin });

  const right = el.querySelector('path[d^="M22 8"]');
  animate(right, { translateX: [0, 1.5, -0.4, 0], translateY: [0, -0.8, 0.2, 0], scale: [1, 1.25, 0.95, 1] }, { duration: 0.3 });

  const left = el.querySelector('path[d^="M4 2"]');
  animate(left, { translateX: [0, -1.5, 0.4, 0], translateY: [0, -0.8, 0.2, 0], scale: [1, 1.25, 0.95, 1] }, { duration: 0.3, delay: τmin });
}
