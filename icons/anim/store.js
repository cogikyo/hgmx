import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const store = el.querySelector("g.store");
  animate(store, { scaleY: [1, 0.93, 1.04, 1] }, { duration: τmax });

  const awning = el.querySelector("g.awning");
  animate(awning, { scaleY: [1, 1.12, 0.94, 1], scaleX: [1, 1.04, 0.98, 1] }, { duration: τmid });

  const door = el.querySelector('path[d^="M15 21"]');
  animate(door, { scaleY: [1, 0.82, 1.06, 1] }, { duration: τmin, delay: τmid });
}
