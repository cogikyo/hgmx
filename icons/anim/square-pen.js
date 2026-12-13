import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const box = el.querySelector("g.box");
  animate(box, { translateY: [0, 0.8, -0.3, 0] }, { duration: τmid, delay: τmin });

  const pen = el.querySelector("g.pen");
  animate(pen, { rotate: [0, -7, 4, 0], translateX: [0, 0.6, -0.2, 0], translateY: [0, -0.6, 0.2, 0] }, { duration: τmax });
}
