import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const sign = el.querySelector("g");
  animate(sign, { rotate: [0, -10, 8, -4, 0] }, { duration: τmax });

  const bar = el.querySelector('path[d="M12 9v4"]');
  animate(bar, { scaleY: [1, 1.18, 0.92, 1] }, { duration: τmid });

  const dot = el.querySelector('path[d^="M12 17"]');
  animate(dot, { scale: [1, 1.45, 0.9, 1] }, { duration: τmin, delay: τmid });
}
