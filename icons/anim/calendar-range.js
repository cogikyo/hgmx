import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const cal = el.querySelector("g.cal");
  animate(cal, { translateY: [0, -1.4, 0.4, 0] }, { duration: τmid });

  const top = el.querySelector('path[d="M17 13h-6"]');
  animate(top, { translateX: [0, -1.4, 0.3, 0], scaleX: [1, 0.72, 1.04, 1] }, { duration: τmid, delay: τmin });

  const bottom = el.querySelector('path[d="M13 17H7"]');
  animate(bottom, { translateX: [0, 1.4, -0.3, 0], scaleX: [1, 0.72, 1.04, 1] }, { duration: τmid, delay: τmin });

  const ends = el.querySelectorAll('path[d$="h.01"]');
  animate(ends, { scale: [1, 1.5, 0.9, 1] }, { duration: τmin, delay: τmid });
}
