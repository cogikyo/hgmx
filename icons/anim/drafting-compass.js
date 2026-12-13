import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const compass = el.querySelector("g");
  animate(compass, { rotate: [0, -13, 8, -2, 0] }, { duration: τmax });

  const arc = el.querySelector('path[d^="M19.136"]');
  animate(arc, { scaleX: [1, 1.08, 0.96, 1] }, { duration: τmid, delay: τmin });
}
