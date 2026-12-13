import { animate, τmax, τmid } from "../motion.js";

export default function (el) {
  const lid = el.querySelector("ellipse");
  animate(lid, { translateY: [0, -1.6, 0.4, 0] }, { duration: τmid });

  const arrow = el.querySelector("g");
  animate(arrow, { rotate: [0, -45, 14, -4, 0], scale: [1, 1.08, 0.96, 1] }, { duration: τmax });
}
