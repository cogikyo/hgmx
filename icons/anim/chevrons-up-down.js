import { animate, τmax } from "../motion.js";

export default function (el) {
  const up = el.querySelector('path[d^="m7 9"]');
  animate(up, { translateY: [0, -2.5, 0.75, 0] }, { duration: τmax });

  const down = el.querySelector('path[d^="m7 15"]');
  animate(down, { translateY: [0, 2.5, -0.75, 0] }, { duration: τmax });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { scaleY: [1, 1.12, 0.94, 1] }, { duration: τmax });
}
