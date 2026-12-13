import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const bubble = el.querySelector("g");
  animate(bubble, { translateY: [0, -1.4, 0.4, 0], scale: [1, 1.05, 0.98, 1] }, { duration: τmax });

  const dots = ["M8 11", "M12 11", "M16 11"].map((d) => el.querySelector(`path[d^="${d}"]`));
  animate(dots, { translateY: [0, -2, 0.5, 0], scale: [1, 1.35, 1] }, { duration: 0.3, delay: stagger(0.06) });
}
