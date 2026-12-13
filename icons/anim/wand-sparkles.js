import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const wand = el.querySelector("g.wand");
  animate(wand, { rotate: [0, -6, 3, 0] }, { duration: τmax });

  const sparkles = el.querySelectorAll("g:not(.wand)");
  animate(sparkles, { scale: [1, 0.7, 1.22, 1] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
