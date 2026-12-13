import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const tri = el.querySelector("path");
  animate(tri, { translateY: [0, -1.2, 0.3, 0], rotate: [0, -8, 4, 0] }, { duration: τmid });

  const sq = el.querySelector("rect");
  animate(sq, { translateX: [0, -0.8, 0.2, 0], rotate: [0, -12, 5, 0] }, { duration: τmid, delay: τmin });

  const circ = el.querySelector("circle");
  animate(circ, { translateX: [0, 0.8, -0.2, 0], scale: [1, 1.18, 0.92, 1] }, { duration: τmin, delay: τmid });
}
