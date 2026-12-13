import { animate, stagger } from "../motion.js";

export default function (el) {
  const tiles = el.querySelectorAll("rect");
  animate(tiles, { scale: [1, 0.86, 1.12, 1], translateY: [0, -1.2, 0.3, 0] }, { duration: 0.3, delay: stagger(0.06) });
}
