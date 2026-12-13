import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const body = el.querySelector("g");
  animate(body, { translateY: [0, 0.8, -0.3, 0], rotate: [0, 2.5, -1, 0] }, { duration: τmax });

  const wheel = el.querySelector('path[d^="M12 7.318"]');
  animate(wheel, { translateY: [0, 2.4, -0.6, 0] }, { duration: τmid });

  const button = el.querySelector("circle");
  animate(button, { scale: [1, 0.72, 1.08, 1] }, { duration: τmid, delay: τmin });
}
