import { animate, τmax } from "../motion.js";

export default function (el) {
  const plane = el.querySelector("g");
  animate(
    plane,
    { translateX: [0, -1.6, 3.8, -0.5, 0], translateY: [0, 1.6, -3.8, 0.5, 0], scale: [1, 0.9, 1.08, 0.98, 1], rotate: [0, -5, 4, -1, 0] },
    { duration: τmax },
  );
}
