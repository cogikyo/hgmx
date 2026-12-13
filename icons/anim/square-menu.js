import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const tile = el.querySelector("g");
  animate(tile, { scaleY: [1, 0.86, 1.05, 1] }, { duration: τmax });

  const top = el.querySelector('path[d="M7 8h10"]');
  animate(top, { translateY: [0, 1.2, -0.4, 0] }, { duration: τmid, delay: τmin });

  const bottom = el.querySelector('path[d="M7 16h10"]');
  animate(bottom, { translateY: [0, -1.2, 0.4, 0] }, { duration: τmid, delay: τmin });
}
