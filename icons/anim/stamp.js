import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const stamp = el.querySelector("g");
  animate(stamp, { translateY: [0, 2, -0.8, 0] }, { duration: τmax, times: [0, 0.38, 0.72, 1] });

  const print = el.querySelector('path[d^="M5 22"]');
  animate(print, { scaleX: [1, 0.85, 1.12, 1] }, { duration: τmid, delay: τmin });
}
