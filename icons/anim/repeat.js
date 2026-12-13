import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const top = el.querySelector("g.top");
  animate(top, { translateX: [0, 2.2, -0.6, 0] }, { duration: τmid });

  const bottom = el.querySelector("g.bottom");
  animate(bottom, { translateX: [0, -2.2, 0.6, 0] }, { duration: τmid, delay: τmin });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { rotate: [0, 180], scale: [1, 0.9, 1.06, 1] }, { duration: τmax });
}
