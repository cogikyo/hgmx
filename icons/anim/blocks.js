import { animate, τmax, τmin, τmid } from "../motion.js";

export default function (el) {
  const block = el.querySelector("rect");
  animate(block, { translateX: [0, 2.2, -0.5, 0], translateY: [0, -2.2, 0.5, 0], rotate: [0, 14, -4, 0] }, { duration: τmax });

  const stack = el.querySelectorAll("path");
  animate(stack, { translateY: [0, 0.8, 0] }, { duration: τmin, delay: τmid });
}
