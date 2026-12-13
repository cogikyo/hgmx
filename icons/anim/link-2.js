import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const left = el.querySelector('path[d^="M9 17"]');
  animate(left, { translateX: [0, -1.4, 0.5, 0] }, { duration: τmax });

  const right = el.querySelector('path[d^="M15 7"]');
  animate(right, { translateX: [0, 1.4, -0.5, 0] }, { duration: τmax });

  const bridge = el.querySelector("line");
  animate(bridge, { scaleX: [1, 1.16, 0.9, 1] }, { duration: τmid, delay: τmin });
}
