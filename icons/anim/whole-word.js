import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const bracket = el.querySelector('path[d^="M22 17"]');
  animate(bracket, { scaleX: [1, 0.94, 1.08, 1] }, { duration: τmax });

  const a = el.querySelector("g.a");
  animate(a, { translateX: [0, 0.3, -0.2, 0], translateY: [0, -1.6, 0.3, 0] }, { duration: τmid, delay: τmin });

  const b = el.querySelector("g.b");
  animate(b, { translateX: [0, -0.3, 0.2, 0], translateY: [0, -1.6, 0.3, 0] }, { duration: τmid, delay: τmin });
}
