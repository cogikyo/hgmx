import { animate, stagger } from "../motion.js";

export default function (el) {
  const lines = el.querySelectorAll("path");
  animate(lines, { translateX: [0, 3, -0.8, 0] }, { duration: 0.3, delay: stagger(0.06) });
}
