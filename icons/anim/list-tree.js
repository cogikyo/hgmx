import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const branches = el.querySelector("g");
  animate(branches, { scaleX: [1, 1.16, 0.96, 1] }, { duration: τmax });

  const root = el.querySelector('path[d="M8 5h13"]');
  animate(root, { translateX: [0, 1.2, -0.3, 0] }, { duration: τmax });

  const children = [el.querySelector('path[d="M13 12h8"]'), el.querySelector('path[d="M13 19h8"]')];
  animate(children, { translateX: [0, 2.4, -0.5, 0] }, { duration: 0.3, delay: stagger(0.09, { startDelay: τmin }) });
}
