import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const branches = el.querySelector("g");
  animate(branches, { scaleX: [1, 1.14, 0.96, 1] }, { duration: τmax });

  const folders = el.querySelectorAll('path[d^="M20 10"], path[d^="M20 21"]');
  animate(folders, { translateX: [0, 2, -0.5, 0] }, { duration: 0.3, delay: stagger(0.09, { startDelay: τmin }) });
}
