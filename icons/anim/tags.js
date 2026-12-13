import { animate, τmax } from "../motion.js";

export default function (el) {
  const front = el.querySelector("g.front");
  animate(front, { rotate: [0, -12, 6, -3, 0] }, { duration: τmax });

  const back = el.querySelector("g.back");
  animate(back, { rotate: [0, -6, 8, -2, 0] }, { duration: τmax });
}
