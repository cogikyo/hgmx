import { animate, τmax } from "../motion.js";

export default function (el) {
  const doc = el.querySelector("g.doc");
  animate(doc, { translateX: [0, -1.2, 0.9, 0], translateY: [0, -1, -0.4, 0], scale: [1, 1.05, 0.98, 1] }, { duration: τmax });

  const lens = el.querySelector("g.lens");
  animate(lens, { scale: [1, 1.16, 1.08, 1], translateX: [0, -1.8, 1.2, 0], translateY: [0, -1.6, -0.6, 0] }, { duration: τmax });
}
