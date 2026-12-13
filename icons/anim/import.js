import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const arrow = el.querySelector("g.arrow");
  animate(arrow, { translateY: [0, 0.8, 0] }, { duration: τmax });

  const box = el.querySelector("g.box");
  animate(box, { translateY: [0, 1, 0] }, { duration: τmid, delay: τmin });
}
