import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const body = el.querySelector("g.body");
  animate(body, { translateY: [0, 0.8, -0.3, 0] }, { duration: τmax });

  const x = el.querySelector("g.x");
  animate(x, { rotate: [0, 180], scale: [1, 1.22, 0.94, 1] }, { duration: τmid, delay: τmin });

  const head = el.querySelector("circle");
  animate(head, { translateY: [0, -1.8, 0.4, 0] }, { duration: τmid, delay: τmin });
}
