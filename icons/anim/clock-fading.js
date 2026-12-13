import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const hands = el.querySelector('path[d^="M12 6v6"]');
  animate(hands, { rotate: [0, 360] }, { duration: τmax });

  const trail = ["M8.644", "M2.83", "M2.5", "M4.636"].map((d) => el.querySelector(`path[d^="${d} "]`));
  animate(trail, { scale: [1, 0.72, 1.12, 1] }, { duration: 0.3, delay: stagger(0.06) });
}
