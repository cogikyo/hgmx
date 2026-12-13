import { animate, τmax } from "../motion.js";

export default function (el) {
  const badge = el.querySelector("g.badge");
  animate(badge, { scale: [1, 0.9, 1.08, 1] }, { duration: τmax });

  const plus = el.querySelectorAll('path[stroke-opacity="1"], path[stroke="none"]');
  animate(plus, { rotate: [0, 180] }, { duration: τmax });
}
