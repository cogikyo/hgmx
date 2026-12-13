import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const corners = el.querySelector("g.corners");
  animate(corners, { scale: [1, 1.12, 0.94, 1] }, { duration: τmax });

  const eye = el.querySelector("g.eye");
  animate(eye, { scaleY: [1, 0.38, 1.06, 1] }, { duration: τmid, delay: τmin });
}
