import { animate, τmax } from "../motion.js";

export default function (el) {
  const disk = el.querySelector("g");
  animate(disk, { translateY: [0, 1.8, -0.5, 0], scaleY: [1, 0.94, 1.03, 1] }, { duration: τmax });
}
