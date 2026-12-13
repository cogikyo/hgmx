import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const top = el.querySelector('path[d="M10 5h11"]');
  animate(top, { translateY: [0, 2.4, -0.5, 0] }, { duration: τmax });

  const bottom = el.querySelector('path[d="M10 19h11"]');
  animate(bottom, { translateY: [0, -2.4, 0.5, 0] }, { duration: τmax });

  const chevrons = [el.querySelector('path[d^="m3 10 "]'), el.querySelector('path[d^="m3 20 "]')];
  animate(chevrons, { translateX: [0, 2, -0.5, 0] }, { duration: 0.3, delay: stagger(0.12, { startDelay: τmin }) });
}
