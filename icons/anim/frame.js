import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const top = el.querySelector('line[y1="6"]');
  animate(top, { translateY: [0, 1.5, -0.4, 0] }, { duration: τmax });

  const bottom = el.querySelector('line[y1="18"]');
  animate(bottom, { translateY: [0, -1.5, 0.4, 0] }, { duration: τmax });

  const left = el.querySelector('line[x1="6"]');
  animate(left, { translateX: [0, 1.5, -0.4, 0] }, { duration: τmid, delay: τmin });

  const right = el.querySelector('line[x1="18"]');
  animate(right, { translateX: [0, -1.5, 0.4, 0] }, { duration: τmid, delay: τmin });
}
