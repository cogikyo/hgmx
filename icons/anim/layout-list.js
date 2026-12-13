import { animate, stagger, τmid, τmin } from "../motion.js";

export default function (el) {
  const thumbs = el.querySelectorAll("rect");
  animate(thumbs, { scale: [1, 1.16, 0.94, 1] }, { duration: 0.3, delay: stagger(0.12) });

  const lines = el.querySelectorAll("path");
  animate(lines, { translateX: [0, 1.8, -0.4, 0] }, { duration: τmid, delay: stagger(0.06, { startDelay: τmin }) });
}
