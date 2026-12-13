import { animate, τmax } from "../motion.js";

export default function (el) {
  const flaps = el.querySelector("g.flaps");
  animate(flaps, { translateY: [0, -1.6, 0.3, 0], scale: [1, 1.04, 0.99, 1] }, { duration: τmax });

  const box = el.querySelector("g.box");
  animate(box, { translateY: [0, 0.8, -0.2, 0] }, { duration: τmax });
}
