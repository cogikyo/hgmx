import { animate, stagger, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const card = el.querySelector("g");
  animate(card, { translateY: [0, -1.6, 0.4, 0], rotate: [0, -4, 2, 0] }, { duration: τmax });

  const lines = el.querySelectorAll('path[d$="h2"]');
  animate(lines, { translateX: [0, 1.2, -0.3, 0] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });

  const head = el.querySelector("circle");
  animate(head, { translateY: [0, -1.2, 0.3, 0] }, { duration: τmid, delay: τmin });
}
