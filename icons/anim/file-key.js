import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g.page");
  animate(page, { translateX: [0, 0.9, -0.3, 0] }, { duration: τmid, delay: τmin });

  const key = el.querySelector("g.key");
  animate(key, { rotate: [0, -14, 8, -4, 0], translateY: [0, -1.4, 0.4, 0] }, { duration: τmax });
}
