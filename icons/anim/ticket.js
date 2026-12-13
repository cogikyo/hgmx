import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const ticket = el.querySelector("g");
  animate(ticket, { translateY: [0, -1.2, 0.3, 0], rotate: [0, -6, 3, 0] }, { duration: τmax });

  const holes = ["M13 5v2", "M13 11v2", "M13 17v2"].map((d) => el.querySelector(`path[d="${d}"]`));
  animate(holes, { scaleY: [1, 1.35, 0.9, 1] }, { duration: 0.3, delay: stagger(0.06) });
}
