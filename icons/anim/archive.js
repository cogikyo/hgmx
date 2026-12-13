import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const lid = el.querySelector("rect");
  animate(lid, { translateY: [0, -2.2, 0.4, 0] }, { duration: τmax });

  const box = el.querySelector("g.box");
  animate(box, { translateY: [0, 0.7, -0.2, 0] }, { duration: τmax });

  const slot = el.querySelector('path[d="M10 12h4"]');
  animate(slot, { scaleX: [1, 1.25, 0.92, 1] }, { duration: τmin, delay: τmid });
}
