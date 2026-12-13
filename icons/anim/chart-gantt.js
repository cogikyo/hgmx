import { animate, stagger } from "../motion.js";

export default function (el) {
  const [top, bottom, mid] = el.querySelectorAll("g");
  animate([top, mid, bottom], { translateX: [0, 1.8, -0.7, 0], scaleX: [1, 0.9, 1.05, 1] }, { duration: 0.3, delay: stagger(0.09) });
}
