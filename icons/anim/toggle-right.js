import { animate, τmax } from "../motion.js";

export default function (el) {
  const toggle = el.querySelector("g");
  animate(toggle, { translateX: [0, 1.6, -0.5, 0], scaleX: [1, 1.07, 0.97, 1], scaleY: [1, 0.94, 1.03, 1] }, { duration: τmax });

  const knob = el.querySelector("circle");
  animate(knob, { scaleX: [1, 1.3, 0.95, 1] }, { duration: τmax });
}
