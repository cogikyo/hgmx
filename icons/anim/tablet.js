import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const tablet = el.querySelector("g");
  animate(tablet, { rotate: [0, -16, 6, 0], scale: [1, 0.96, 1.03, 1] }, { duration: τmax });

  const button = el.querySelector("line");
  animate(button, { scale: [1, 1.5, 0.9, 1] }, { duration: τmin, delay: τmid });
}
