import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const group = el.querySelector("g");
  animate(group, { rotate: [0, -14, 6, 0], scale: [1, 0.9, 1.08, 1] }, { duration: τmax });

  const circles = el.querySelectorAll("circle");
  animate(circles, { scale: [1, 1.35, 0.85, 1] }, { duration: 0.3, delay: stagger(0.06) });
}
