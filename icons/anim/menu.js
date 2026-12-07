import { animate, τmax } from "../motion.js";

export default function (el) {
  const top = el.querySelector('path[d="M4 5h16"]');
  animate(top, { translateY: [0, 4, -1, 0] }, { duration: τmax });

  const bottom = el.querySelector('path[d="M4 19h16"]');
  animate(bottom, { translateY: [0, -4, 1, 0] }, { duration: τmax });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { scaleY: [1, 0.8, 1.05, 1] }, { duration: τmax });
}
