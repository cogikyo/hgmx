import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const badge = el.querySelector("g.badge");
  animate(badge, { scale: [1, 0.92, 1.06, 1] }, { duration: τmax });

  const mark = el.querySelectorAll('g.mark, path[stroke="none"]');
  animate(mark, { rotate: [0, -16, 13, -7, 0] }, { duration: τmax });

  const dot = el.querySelector('line[y1="16"]');
  animate(dot, { scale: [1, 1.45, 0.9, 1] }, { duration: τmin, delay: τmid });
}
