import { animate, stagger, τmid, τmin } from "../motion.js";

export default function (el) {
  const cal = el.querySelector("g.cal");
  animate(cal, { translateY: [0, -1.4, 0.4, 0] }, { duration: τmid });

  const days = el.querySelectorAll('path[d$="h.01"]');
  animate(days, { scale: [1, 1.55, 0.9, 1] }, { duration: 0.3, delay: stagger(0.03, { startDelay: τmin }) });
}
