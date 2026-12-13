import { animate, stagger, τmid, τmin } from "../motion.js";

export default function (el) {
  const box = el.querySelector("rect");
  animate(box, { scale: [1, 1.24, 0.92, 1] }, { duration: τmid });

  const tick = el.querySelector('path[d^="m3 17"]');
  animate(tick, { scale: [1, 1.28, 0.94, 1], translateY: [0, -1, 0.3, 0] }, { duration: τmid, delay: τmin });

  const lines = el.querySelectorAll('path[d$="h8"]');
  animate(lines, { translateX: [0, 1.8, -0.4, 0] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
