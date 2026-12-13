import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const screen = el.querySelector("g.screen");
  animate(screen, { translateY: [0, 1.1, -0.35, 0], scale: [1, 0.96, 1.03, 1] }, { duration: τmax });

  const arrow = el.querySelector("g.arrow");
  animate(arrow, { translateY: [0, 1.6, -0.4, 0] }, { duration: τmid, delay: τmin });
}
