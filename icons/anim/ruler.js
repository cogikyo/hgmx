import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const ruler = el.querySelector("g");
  animate(ruler, { rotate: [0, -10, 5, 0], translateX: [0, -0.8, 0.4, 0], translateY: [0, -0.8, 0.4, 0] }, { duration: τmax });

  const ticks = ["m8.5", "m11.5", "m14.5", "m17.5"].map((d) => el.querySelector(`path[d^="${d}"]`));
  animate(ticks, { scale: [1, 1.35, 0.9, 1] }, { duration: 0.3, delay: stagger(0.06) });
}
