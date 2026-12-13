import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const shield = el.querySelector("g");
  animate(shield, { scale: [1, 0.92, 1.08, 1], translateY: [0, -1.4, 0.3, 0] }, { duration: τmax });

  const tick = el.querySelector('path[d^="m9 12"]');
  animate(tick, { scale: [1, 1.28, 0.94, 1] }, { duration: τmid, delay: τmin });
}
