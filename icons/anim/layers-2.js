import { animate, τmax } from "../motion.js";

export default function (el) {
  const top = el.querySelector('path[d^="M13 13.74"]');
  animate(top, { translateY: [0, -1.8, 0.4, 0] }, { duration: τmax });

  const under = el.querySelector("g.under");
  animate(under, { translateY: [0, 1.8, -0.4, 0] }, { duration: τmax });
}
