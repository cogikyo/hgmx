import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const eye = el.querySelector("g");
  animate(eye, { scaleY: [1, 0.7, 1.06, 1] }, { duration: τmid });

  const slash = el.querySelector('path[d="m2 2 20 20"]');
  animate(slash, { scale: [1, 1.08, 0.96, 1] }, { duration: τmid, delay: τmin });
}
