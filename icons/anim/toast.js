import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const slice = el.querySelector("g");
  animate(slice, { translateY: [0, -3.2, 0.8, 0], scaleY: [1, 1.08, 0.94, 1], scaleX: [1, 0.95, 1.04, 1] }, { duration: τmax });

  const butter = el.querySelector('path[d^="M7.5"]');
  animate(butter, { scale: [1, 1.15, 0.95, 1] }, { duration: τmin, delay: τmid });
}
