import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const box = el.querySelector("g.box");
  animate(box, { scale: [1, 0.93, 1.03, 1] }, { duration: τmid });

  const arrow = el.querySelector("g.arrow");
  animate(arrow, { translateX: [0, 2.2, -0.5, 0], translateY: [0, -2.2, 0.5, 0] }, { duration: τmid, delay: τmin });
}
