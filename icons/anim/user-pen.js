import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const pen = el.querySelector('path[d*="21.378"]');
  animate(pen, { rotate: [0, -10, 8, -4, 0], translateX: [0, 0.6, -0.4, 0] }, { duration: τmax });

  const body = el.querySelector("g.body");
  animate(body, { translateY: [0, 0.8, -0.3, 0] }, { duration: τmax });

  const head = el.querySelector("circle");
  animate(head, { translateY: [0, -1.8, 0.4, 0] }, { duration: τmid, delay: τmin });
}
