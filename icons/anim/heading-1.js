import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const heading = el.querySelector("g");
  animate(heading, { scaleY: [1, 1.18, 0.95, 1] }, { duration: τmax });

  const numeral = el.querySelector('path[d^="m17 12"]');
  animate(numeral, { translateY: [0, -2.4, 0.5, 0], scale: [1, 1.14, 0.96, 1] }, { duration: τmid, delay: τmin });
}
