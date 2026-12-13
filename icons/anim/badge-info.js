import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const badge = el.querySelector("g");
  animate(badge, { scale: [1, 0.86, 1.1, 1], translateY: [0, 0.6, -1.2, 0] }, { duration: τmax });

  const glyph = el.querySelectorAll("line");
  animate(glyph, { translateY: [0, -1.8, 0.5, 0] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
