import { animate, τmax } from "../motion.js";

export default function (el) {
  const star = el.querySelector("path");
  animate(star, { scale: [1, 0.78, 1.2, 1], rotate: [0, 360] }, { duration: τmax });
}
