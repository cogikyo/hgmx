import { animate, τmax } from "../motion.js";

export default function (el) {
  const pin = el.querySelector("g");
  animate(pin, { translateY: [0, -2.5, 1.2, 0], scaleY: [1, 1.03, 0.92, 1] }, { duration: τmax });
}
