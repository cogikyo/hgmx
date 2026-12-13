import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const pill = el.querySelector("g");
  animate(pill, { translateY: [0, -1.5, 0.4, 0], scale: [1, 1.05, 0.98, 1] }, { duration: τmax });

  const dots = ["M7", "M12", "M17"].map((x) => el.querySelector(`path[d="${x} 12h.01"]`));
  animate(dots, { translateY: [0, -1.8, 0.3, 0], scale: [1, 1.4, 1] }, { duration: 0.3, delay: stagger(0.06) });
}
