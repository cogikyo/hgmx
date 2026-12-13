import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const frame = el.querySelector("g");
  animate(frame, { translateX: [0, -0.5, 0.15, 0], translateY: [0, -0.4, 0.1, 0], scale: [1, 0.97, 1.02, 1] }, { duration: τmax });

  const inset = el.querySelector("rect");
  animate(inset, { translateX: [0, 1.5, -0.3, 0], translateY: [0, 1.2, -0.25, 0], scale: [1, 1.07, 0.98, 1] }, { duration: τmid, delay: τmin });
}
