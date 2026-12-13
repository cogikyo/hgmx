import { animate, stagger, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const arrow = el.querySelector("g");
  animate(arrow, { translateX: [0, -0.7, 0.3, 0], translateY: [0, -1.2, 0.3, 0] }, { duration: τmax });

  const first = el.querySelector('path[d="M3 5h6"]');
  animate(first, { scaleX: [1, 1.18, 0.95, 1] }, { duration: τmid, delay: τmin });

  const lower = el.querySelectorAll('path[d="M3 12h13"], path[d="M3 19h13"]');
  animate(lower, { translateX: [0, -1.4, 0.3, 0] }, { duration: 0.3, delay: stagger(0.06) });
}
