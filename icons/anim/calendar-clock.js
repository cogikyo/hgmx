import { animate, τmax, τmid } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g.page");
  animate(page, { translateY: [0, -1, 0.3, 0] }, { duration: τmid });

  const hands = el.querySelectorAll('path[d^="M16 14"], :scope > path[stroke="none"]');
  animate(hands, { rotate: [0, 360] }, { duration: τmax });
}
