import { animate, τmax } from "../motion.js";

export default function (el) {
  const rocket = el.querySelector("g");
  animate(rocket, { translateX: [0, 3, -1, 0], translateY: [0, -3, 1, 0] }, { duration: τmax });

  const flame = el.querySelector('path[d^="M4.5"]');
  animate(flame, { scale: [1, 1.38, 0.85, 1], translateX: [0, -1.2, 0.3, 0], translateY: [0, 1.2, -0.3, 0] }, { duration: τmax });
}
