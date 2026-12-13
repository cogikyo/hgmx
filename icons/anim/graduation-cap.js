import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const [cap, tassel] = el.querySelectorAll("g");
  animate(cap, { translateY: [0, -4, 1, 0], rotate: [0, -14, 5, 0] }, { duration: τmax });
  animate(tassel, { rotate: [0, -22, 6, 0] }, { duration: τmid, delay: τmin });
}
