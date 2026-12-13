import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const badge = el.querySelectorAll('circle[r="10"], path[stroke="none"]');
  animate(badge, { scale: [1, 0.92, 1.07, 1] }, { duration: τmax });

  const head = el.querySelector('circle[r="3"]');
  animate(head, { translateY: [0, -1.6, 0.4, 0] }, { duration: τmid, delay: τmin });
}
