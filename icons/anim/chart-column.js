import { animate, stagger } from "../motion.js";

export default function (el) {
  const [right, mid, left] = el.querySelectorAll("g");
  animate([left, mid, right], { scaleY: [1, 0.65, 1.12, 1] }, { duration: 0.3, delay: stagger(0.06) });
}
