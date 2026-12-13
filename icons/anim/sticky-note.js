import { animate, τmax } from "../motion.js";

export default function (el) {
  const note = el.querySelector("g");
  animate(note, { rotate: [0, -12, 4, 0], translateY: [0, -3.2, 0.8, 0] }, { duration: τmax });
}
