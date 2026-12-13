import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const box = el.querySelector("g.box");
  animate(box, { scale: [1, 0.94, 1.04, 1] }, { duration: τmax });

  const plus = el.querySelector("g.plus");
  animate(plus, { scale: [1, 0.84, 1.04, 1], rotate: [0, 180] }, { duration: τmid, delay: τmin });
}
