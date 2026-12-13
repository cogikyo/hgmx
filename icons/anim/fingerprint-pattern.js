import { animate, stagger } from "../motion.js";

export default function (el) {
  const ridges = el.querySelectorAll("path");
  animate(ridges, { scale: [1, 1.08, 0.96, 1] }, { duration: 0.3, delay: stagger(0.03) });
}
