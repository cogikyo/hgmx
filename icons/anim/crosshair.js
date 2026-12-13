import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const scope = el.querySelector("g");
  animate(scope, { translateX: [0, -3.5, 2, 0], translateY: [0, -2.5, -1.5, 0] }, { duration: τmax });

  const ticks = el.querySelector("g g");
  animate(ticks, { rotate: [0, -14, 8, 0], scale: [1, 0.95, 1.03, 1] }, { duration: τmid, delay: τmin });
}
