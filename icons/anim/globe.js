import { animate, τmax } from "../motion.js";

export default function (el) {
  const meridian = el.querySelector('path[d^="M12 2"]');
  animate(meridian, { scaleX: [1, -1, 1] }, { duration: τmax });

  const ring = el.querySelector("circle");
  animate(ring, { scale: [1, 1.05, 0.98, 1] }, { duration: τmax });
}
