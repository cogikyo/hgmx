import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const shield = el.querySelector("g");
  animate(shield, { scale: [1, 0.9, 1.05, 1], translateY: [0, 1.4, -0.4, 0] }, { duration: τmax });

  const minus = el.querySelector('path[d="M9 12h6"]');
  animate(minus, { scaleX: [1, 0.6, 1.15, 1] }, { duration: τmid, delay: τmin });
}
