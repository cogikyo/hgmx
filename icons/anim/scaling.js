import { animate, τmax } from "../motion.js";

export default function (el) {
  const box = el.querySelector("g.box");
  animate(box, { scale: [1, 1.05, 0.98, 1] }, { duration: τmax });

  const arrow = el.querySelector("g.arrow");
  animate(arrow, { translateX: [0, 1.8, -0.3, 0], translateY: [0, -1.8, 0.3, 0] }, { duration: τmax });
}
