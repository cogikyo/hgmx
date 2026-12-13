import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const lid = el.querySelector("ellipse");
  animate(lid, { translateY: [0, -1.6, 0.4, 0] }, { duration: τmax });

  const band = el.querySelector('path[d^="M3 12"]');
  animate(band, { translateY: [0, 0.9, -0.3, 0] }, { duration: τmid, delay: τmin });

  const body = el.querySelectorAll('path[d^="M3 5V19"], path[stroke="none"]');
  animate(body, { translateY: [0, 0.7, -0.25, 0] }, { duration: τmax });
}
