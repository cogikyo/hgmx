import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const spline = el.querySelector("g");
  animate(spline, { scale: [1, 0.92, 1.06, 1], rotate: [0, -6, 4, 0] }, { duration: τmax });

  const start = el.querySelector('circle[cx="5"]');
  animate(start, { scale: [1, 1.28, 0.92, 1] }, { duration: τmin });

  const end = el.querySelector('circle[cx="19"]');
  animate(end, { scale: [1, 1.28, 0.92, 1] }, { duration: τmin, delay: τmid });
}
