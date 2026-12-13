import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const arc = el.querySelector('path[d^="M15.6"]');
  animate(arc, { scale: [1, 0.97, 1.02, 1] }, { duration: τmax });

  const needle = el.querySelector('path[d^="M13.4"]');
  animate(needle, { rotate: [0, 0, -75, 0, 0], scale: [1, 0.6, 0.6, 0.6, 1] }, { duration: τmax });

  const hub = el.querySelector("circle");
  animate(hub, { scale: [1, 1.25, 0.95, 1] }, { duration: τmid, delay: τmin });
}
