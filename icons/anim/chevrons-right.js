import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const chevrons = [el.querySelector('path[d^="m13 17"]'), el.querySelector('path[d^="m6 17"]')];
  animate(chevrons, { translateX: [0, 3, -1, 0] }, { duration: 0.3, delay: stagger(0.12) });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { translateX: [0, 2.5, -0.8, 0] }, { duration: τmax });
}
