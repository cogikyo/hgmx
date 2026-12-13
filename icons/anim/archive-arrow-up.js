import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const lid = el.querySelector("rect");
  animate(lid, { translateY: [0, -2.2, 0.4, 0] }, { duration: τmax });

  const arrow = el.querySelector("g.arrow");
  animate(arrow, { translateY: [0, -1.6, 0.4, 0] }, { duration: τmax });

  const box = el.querySelector("g.box");
  animate(box, { translateY: [0, 0.6, -0.2, 0] }, { duration: τmid, delay: τmin });
}
