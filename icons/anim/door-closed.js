import { animate, τmax } from "../motion.js";

export default function (el) {
  const door = el.querySelector("g");
  animate(door, { scaleX: [1, 0.82, 1] }, { duration: τmax });
}
