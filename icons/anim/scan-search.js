import { animate, τmax } from "../motion.js";

export default function (el) {
  const [corners, lens] = el.querySelectorAll("g");
  animate(corners, { scale: [1, 1.12, 0.95, 1] }, { duration: τmax });

  animate(lens, { scale: [1, 1.16, 1.06, 1], translateX: [0, 1.8, -1.5, 0], translateY: [0, -1.5, -0.8, 0] }, { duration: τmax });
}
