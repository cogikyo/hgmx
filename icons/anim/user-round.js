import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const body = el.querySelector("g.body");
  animate(body, { translateY: [0, 0.8, -0.3, 0], scaleX: [1, 1.04, 0.98, 1] }, { duration: τmax });

  const head = el.querySelector("circle");
  animate(head, { translateY: [0, -1.8, 0.4, 0] }, { duration: τmid, delay: τmin });
}
