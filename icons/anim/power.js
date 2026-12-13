import { animate, τmax } from "../motion.js";

export default function (el) {
  const stem = el.querySelector('path[d="M12 2v10"]');
  animate(stem, { translateY: [0, 2.5, -0.75, 0] }, { duration: τmax });

  const arc = el.querySelector('path[d^="M18.4"]');
  animate(arc, { scale: [1, 0.9, 1.08, 1] }, { duration: τmax });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { scale: [1, 0.88, 1.08, 1] }, { duration: τmax });
}
