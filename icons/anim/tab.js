import { animate, τmax } from "../motion.js";

export default function (el) {
  const tab = el.querySelector("g");
  animate(tab, { scaleY: [1, 0.82, 1.12, 1], scaleX: [1, 1.06, 0.97, 1] }, { duration: τmax });
}
