import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const lid = el.querySelector("ellipse");
  animate(lid, { translateY: [0, -1.5, 0.3, 0] }, { duration: τmid });

  const body = el.querySelectorAll('path[d^="M3 "], path[d^="M21"], path[d^="M19.323"], path[stroke="none"]');
  animate(body, { translateY: [0, 0.6, -0.2, 0] }, { duration: τmid, delay: τmin });

  const bars = el.querySelectorAll('path[d^="m17 17"], path[d^="m22 17"]');
  animate(bars, { scale: [1, 0.84, 1.16, 1], rotate: [0, 180] }, { duration: 0.3, delay: τmin });
}
