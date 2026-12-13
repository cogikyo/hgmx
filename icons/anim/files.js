import { animate, τmax } from "../motion.js";

export default function (el) {
  const front = el.querySelector("g.front");
  animate(front, { translateX: [0, 1.5, -0.4, 0], translateY: [0, -1.5, 0.4, 0] }, { duration: τmax });

  const back = el.querySelector("g.back");
  animate(back, { translateX: [0, -1.2, 0.3, 0], translateY: [0, 1.2, -0.3, 0] }, { duration: τmax });
}
