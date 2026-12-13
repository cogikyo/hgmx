import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const plugA = el.querySelector("g.plug-a");
  animate(plugA, { rotate: [0, -9, 4, 0] }, { duration: τmax });

  const plugB = el.querySelector("g.plug-b");
  animate(plugB, { rotate: [0, -9, 4, 0] }, { duration: τmax });

  const cord = el.querySelector('path[d^="M19 14"]');
  animate(cord, { scaleY: [1, 0.96, 1.03, 1] }, { duration: τmax });

  const prongs = el.querySelectorAll('path[d="M17 21v-2"], path[d="M21 21v-2"], path[d="M3 5V3"], path[d="M7 5V3"]');
  animate(prongs, { scaleY: [1, 1.35, 0.9, 1] }, { duration: τmin, delay: τmid });
}
