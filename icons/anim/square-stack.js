import { animate, τmax } from "../motion.js";

export default function (el) {
  const back = el.querySelector("g.back");
  animate(back, { translateX: [0, -1.6, 0.4, 0], translateY: [0, -1.6, 0.4, 0] }, { duration: τmax });

  const mid = el.querySelector("g.mid");
  animate(mid, { scale: [1, 1.05, 0.98, 1] }, { duration: τmax });

  const front = el.querySelector("rect");
  animate(front, { translateX: [0, 1.8, -0.5, 0], translateY: [0, 1.8, -0.5, 0] }, { duration: τmax });
}
