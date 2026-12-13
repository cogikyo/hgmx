import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const lid = el.querySelector("ellipse");
  animate(lid, { translateY: [0, -1.6, 0.4, 0] }, { duration: τmid });

  const bolt = el.querySelector('path[d^="M21 12"]');
  animate(bolt, { translateX: [0, 0.75, 0], translateY: [0, 1.2, -0.6, 0] }, { duration: τmax });

  const body = el.querySelectorAll('path[d^="M3 5"], path[d^="M21 5"], path[d^="M3 12"], path[stroke="none"]');
  animate(body, { translateY: [0, 0.6, -0.2, 0] }, { duration: τmid, delay: τmin });
}
