import { animate, τmax } from "../motion.js";

export default function (el) {
  const key = el.querySelector("g");
  animate(
    key,
    { rotate: [0, 18, -10, 4, 0], translateX: [0, -1.8, 0.4, 0], translateY: [0, 1.8, -0.4, 0] },
    { duration: τmax },
  );
}
