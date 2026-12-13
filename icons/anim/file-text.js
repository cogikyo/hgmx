import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g");
  animate(page, { translateY: [0, -1.4, 0.4, 0], rotate: [0, -2.5, 1, 0] }, { duration: τmax });

  const lines = el.querySelectorAll('path[d$="H8"]');
  animate(lines, { translateX: [0, 1.8, -0.4, 0] }, { duration: 0.3, delay: stagger(0.06) });
}
