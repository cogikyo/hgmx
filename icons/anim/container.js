import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const hull = el.querySelector("g");
  animate(hull, { translateY: [0, -1.6, 0.5, 0], rotate: [0, -2.5, 1.2, 0] }, { duration: τmax });

  const ribs = [el.querySelector('path[d^="M14 19.8"]'), el.querySelector('path[d^="M18 17.5"]')];
  animate(ribs, { scaleY: [1, 0.72, 1.08, 1] }, { duration: 0.3, delay: stagger(0.09, { startDelay: τmin }) });
}
