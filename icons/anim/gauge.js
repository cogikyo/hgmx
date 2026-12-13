import { animate, τmax } from "../motion.js";

export default function (el) {
  const dial = el.querySelectorAll('path[d^="M3.34"]');
  animate(dial, { scale: [1, 1.06, 0.98, 1] }, { duration: τmax });

  const needle = el.querySelector('path[d^="m12 14"]');
  animate(needle, { rotate: [0, 32, -40, 10, 0] }, { duration: τmax });
}
