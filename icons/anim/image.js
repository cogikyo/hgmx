import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const photo = el.querySelector("g");
  animate(photo, { rotate: [0, -6, 3, 0], translateY: [0, -1.2, 0.3, 0] }, { duration: τmax });

  const sun = el.querySelector("circle");
  animate(sun, { scale: [1, 1.16, 0.94, 1] }, { duration: τmid, delay: τmin });
}
