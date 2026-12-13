import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const badge = el.querySelector("g");
  animate(badge, { translateY: [0, -2.4, 0.6, 0], scale: [1, 0.94, 1.06, 1] }, { duration: τmax });

  const glyph = el.querySelectorAll('path:not([stroke="none"])');
  animate(glyph, { translateY: [0, -1.6, 0.4, 0] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
