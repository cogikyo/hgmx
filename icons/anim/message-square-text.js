import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const bubble = el.querySelector("g");
  animate(bubble, { translateY: [0, -1.4, 0.4, 0], rotate: [0, -3, 1, 0] }, { duration: τmax });

  const lines = ["M7 7", "M7 11", "M7 15"].map((d) => el.querySelector(`path[d^="${d}"]`));
  animate(lines, { translateX: [0, 1.6, -0.4, 0] }, { duration: 0.3, delay: stagger(0.06) });
}
