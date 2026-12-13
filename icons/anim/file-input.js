import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g.page");
  animate(page, { translateX: [0, 0.9, -0.3, 0] }, { duration: τmid, delay: τmin });

  const arrow = el.querySelector("g.arrow");
  animate(arrow, { translateX: [0, -0.5, 1, -0.2, 0] }, { duration: τmax });
}
