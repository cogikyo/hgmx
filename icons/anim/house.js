import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const home = el.querySelector("g");
  animate(home, { scaleY: [1, 0.88, 1.09, 1], scaleX: [1, 1.06, 0.96, 1] }, { duration: τmax });

  const door = el.querySelector('path[d^="M15 21"]');
  animate(door, { scaleY: [1, 1.12, 0.96, 1] }, { duration: τmin, delay: τmid });
}
