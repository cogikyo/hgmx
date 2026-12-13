import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const scroll = el.querySelector("g");
  animate(scroll, { scaleY: [1, 0.88, 1.07, 1], translateY: [0, -1.2, 0.4, 0] }, { duration: τmax });

  const lines = [el.querySelector('path[d="M15 8h-5"]'), el.querySelector('path[d="M15 12h-5"]')];
  animate(lines, { translateX: [0, 1.6, -0.4, 0] }, { duration: 0.3, delay: stagger(0.12) });
}
