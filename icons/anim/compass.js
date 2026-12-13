import { animate, τmax } from "../motion.js";

export default function (el) {
  const needle = el.querySelectorAll("path");
  animate(needle, { rotate: [0, 390, 345, 360] }, { duration: τmax });
}
