import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const screen = el.querySelector("g");
  animate(screen, { scale: [1, 1.06, 0.98, 1] }, { duration: τmax });

  const phone = el.querySelector("rect");
  animate(phone, { rotate: [0, -10, 10, -6, 0] }, { duration: τmid, delay: τmin });
}
