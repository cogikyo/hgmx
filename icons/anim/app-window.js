import { animate, stagger, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const win = el.querySelector("g");
  animate(win, { translateY: [0, -1.2, 0.3, 0], scale: [1, 1.04, 0.99, 1] }, { duration: τmax });

  const tabs = [el.querySelector('path[d="M6 4v4"]'), el.querySelector('path[d="M10 4v4"]')];
  animate(tabs, { translateX: [0, 1.5, -0.4, 0] }, { duration: τmid, delay: stagger(0.06, { startDelay: τmin }) });
}
