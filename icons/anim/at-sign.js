import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const tail = el.querySelector("path");
  animate(tail, { rotate: [0, -18, 8, 0] }, { duration: τmax });

  const bowl = el.querySelector("circle");
  animate(bowl, { scale: [1, 1.2, 0.94, 1] }, { duration: τmid, delay: τmin });
}
