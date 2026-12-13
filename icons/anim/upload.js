import { animate, τmax, τmin } from "../motion.js";

export default function (el) {
  const arrow = el.querySelector("g");
  animate(arrow, { translateY: [0, -2.5, 0.75, 0] }, { duration: τmax });

  const tray = el.querySelector('path[d^="M21 15"]');
  animate(tray, { scaleY: [1, 0.75, 1] }, { duration: τmin });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { translateY: [0, -2, 0.6, 0] }, { duration: τmax });
}
