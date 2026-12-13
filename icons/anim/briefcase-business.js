import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const briefcase = el.querySelector("g");
  animate(briefcase, { translateY: [0, -2.8, 0.8, 0] }, { duration: τmax });

  const body = el.querySelector("g g");
  animate(body, { translateY: [0, 0.8, -0.3, 0] }, { duration: τmid, delay: τmin });

  const clasp = el.querySelector('path[d="M12 12h.01"]');
  animate(clasp, { scale: [1, 1.45, 1] }, { duration: τmin, delay: τmid });
}
