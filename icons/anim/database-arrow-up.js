import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const lid = el.querySelector("ellipse");
  animate(lid, { translateY: [0, -1.6, 0.4, 0] }, { duration: τmid });

  const arrow = el.querySelector("g.arrow");
  animate(arrow, { translateY: [0, -1.3, 0.3, 0] }, { duration: τmax });

  const body = el.querySelectorAll('path[d^="M3 "], path[d^="M21"], path[stroke="none"]');
  animate(body, { translateY: [0, 0.6, -0.2, 0] }, { duration: τmid, delay: τmin });
}
