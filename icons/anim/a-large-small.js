import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const large = el.querySelector("g.large");
  animate(large, { scale: [1, 1.14, 0.96, 1] }, { duration: τmax });

  const small = el.querySelector("g.small");
  animate(small, { scale: [1, 0.84, 1.16, 1] }, { duration: τmid, delay: τmin });
}
