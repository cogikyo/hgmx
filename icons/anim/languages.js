import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const cjk = el.querySelector("g.cjk");
  animate(cjk, { translateX: [0, 0.7, -0.2, 0], translateY: [0, 0.7, -0.2, 0], scale: [1, 0.94, 1.06, 1] }, { duration: τmax });

  const latin = el.querySelector("g.latin");
  animate(latin, { translateX: [0, -0.4, 0.2, 0], translateY: [0, -0.4, 0.2, 0], scale: [1, 1.12, 0.96, 1] }, { duration: τmid, delay: τmin });
}
