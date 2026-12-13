import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const top = el.querySelector('line[y1="9"]');
  animate(top, { translateX: [0, 1.6, -0.4, 0] }, { duration: τmax });

  const bottom = el.querySelector('line[y1="15"]');
  animate(bottom, { translateX: [0, -1.6, 0.4, 0] }, { duration: τmax });

  const left = el.querySelector('line[x1="10"]');
  animate(left, { translateY: [0, -1.6, 0.4, 0] }, { duration: τmid, delay: τmin });

  const right = el.querySelector('line[x1="16"]');
  animate(right, { translateY: [0, 1.6, -0.4, 0] }, { duration: τmid, delay: τmin });
}
