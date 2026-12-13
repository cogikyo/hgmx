import { animate, τmax } from "../motion.js";

export default function (el) {
  const top = el.querySelector('path[d^="M12.83"]');
  animate(top, { translateY: [0, -2.2, 0.5, 0] }, { duration: τmax });

  const middle = el.querySelector('path[d^="M2 12"]');
  animate(middle, { translateY: [0, 0.5, -0.2, 0] }, { duration: τmax });

  const bottom = el.querySelector('path[d^="M2 17"]');
  animate(bottom, { translateY: [0, 2, -0.5, 0] }, { duration: τmax });
}
