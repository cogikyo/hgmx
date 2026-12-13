import { animate, τmax } from "../motion.js";

export default function (el) {
  const arrow = el.querySelector("g");
  animate(arrow, { rotate: [0, -36, 10, 0] }, { duration: τmax });

  const hands = el.querySelector('path[d^="M12 7"]');
  animate(hands, { rotate: [0, -360] }, { duration: τmax });
}
