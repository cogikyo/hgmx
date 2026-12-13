import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const arms = el.querySelector('path[d^="m6 8"]');
  animate(arms, { scaleY: [1, 0.65, 1.15, 1], translateY: [0, -1, 0.3, 0] }, { duration: τmax });

  const head = el.querySelector("circle");
  animate(head, { translateY: [0, -1.8, 0.4, 0] }, { duration: τmid, delay: τmin });
}
