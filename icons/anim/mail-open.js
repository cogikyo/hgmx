import { animate, τmax } from "../motion.js";

export default function (el) {
  const envelope = el.querySelector("g");
  animate(envelope, { scaleY: [1, 0.88, 1.1, 1], scaleX: [1, 1.05, 0.97, 1], translateY: [0, 0.8, -1.2, 0] }, { duration: τmax });
}
