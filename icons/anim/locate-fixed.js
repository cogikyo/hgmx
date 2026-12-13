import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const reticle = el.querySelector("g");
  animate(reticle, { scale: [1, 1.12, 0.93, 1], rotate: [0, 15, -5, 0] }, { duration: τmax });

  const target = el.querySelector('circle[r="3"]');
  animate(target, { scale: [1, 1.22, 1] }, { duration: τmin, delay: τmid });
}
