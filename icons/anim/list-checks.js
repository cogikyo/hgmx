import { animate, stagger, τmin } from "../motion.js";

export default function (el) {
  const ticks = [el.querySelector('path[d^="m3 7"]'), el.querySelector('path[d^="m3 17"]')];
  animate(ticks, { scale: [1, 1.28, 0.94, 1], translateY: [0, -1.2, 0.3, 0] }, { duration: 0.3, delay: stagger(0.12) });

  const lines = el.querySelectorAll('path[d$="h8"]');
  animate(lines, { translateX: [0, 1.8, -0.4, 0] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
