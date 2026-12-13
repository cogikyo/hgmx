import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const shield = el.querySelector("g");
  animate(shield, { scale: [1, 0.94, 1.06, 1], translateY: [0, -1.4, 0.3, 0] }, { duration: τmax });

  const head = el.querySelector("circle");
  animate(head, { translateY: [0, -1.6, 0.4, 0] }, { duration: τmid, delay: τmin });
}
