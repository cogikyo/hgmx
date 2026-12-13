import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const tile = el.querySelector("g");
  animate(tile, { scaleX: [1, 1.1, 0.96, 1], scaleY: [1, 0.92, 1.04, 1] }, { duration: τmax });

  const glyph = el.querySelector('path[d^="M8 12"]');
  animate(glyph, { scale: [1, 1.2, 0.95, 1] }, { duration: τmid, delay: τmin });
}
