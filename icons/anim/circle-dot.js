import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const ring = el.querySelector("g.ring");
  animate(ring, { scale: [1, 0.9, 1.04, 1] }, { duration: τmax });

  const dot = el.querySelector("g.dot");
  animate(dot, { scale: [1, 1.45, 0.92, 1] }, { duration: τmid, delay: τmin });
}
