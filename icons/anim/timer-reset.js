import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const button = el.querySelector('path[d="M10 2h4"]');
  animate(button, { translateY: [0, 2, 0] }, { duration: τmin });

  const arrow = el.querySelector("g.arrow");
  animate(arrow, { rotate: [0, 24, -8, 0] }, { duration: τmax });

  const hand = el.querySelector('path[d^="M12 14"]');
  animate(hand, { rotate: [0, -100, 12, 0] }, { duration: τmid, delay: τmin });
}
