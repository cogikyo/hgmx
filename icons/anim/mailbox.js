import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const box = el.querySelector("g");
  animate(box, { translateY: [0, -1.2, 0.3, 0], rotate: [0, -4, 2.5, 0] }, { duration: τmax });

  const flag = el.querySelector("polyline");
  animate(flag, { rotate: [0, -30, 10, 0] }, { duration: τmid, delay: τmin });
}
