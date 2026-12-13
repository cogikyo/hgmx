import { animate, τmax } from "../motion.js";

export default function (el) {
  const upper = el.querySelector("g");
  animate(upper, { translateX: [0, -1.6, 1.2, 0], translateY: [0, 1.6, -1.2, 0] }, { duration: τmax });

  const lower = el.querySelector('circle[cx="9"]');
  animate(lower, { translateX: [0, 1.6, -1.2, 0], translateY: [0, -1.6, 1.2, 0] }, { duration: τmax });
}
