import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g");
  animate(page, { translateY: [0, -1.4, 0.4, 0] }, { duration: τmax });

  const body = el.querySelector('path[d^="M16 22"]');
  animate(body, { scaleY: [1, 0.9, 1.06, 1] }, { duration: τmid, delay: τmin });

  const head = el.querySelector("circle");
  animate(head, { translateY: [0, -1.8, 0.4, 0] }, { duration: τmid, delay: τmin });
}
