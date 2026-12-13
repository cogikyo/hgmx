import { animate, τmax, τmid } from "../motion.js";

export default function (el) {
  const arrow = el.querySelector("g.arrow");
  animate(arrow, { translateX: [0, 2.2, -0.5, 0], translateY: [0, -2.2, 0.5, 0] }, { duration: τmax });

  const box = el.querySelector("g.box");
  animate(box, { translateX: [0, -0.6, 0.2, 0], translateY: [0, 0.6, -0.2, 0] }, { duration: τmid });
}
