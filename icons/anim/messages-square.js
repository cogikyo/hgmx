import { animate, τmax, τmid } from "../motion.js";

export default function (el) {
  const first = el.querySelector('path[d^="M16 10"]');
  animate(
    first,
    { translateX: [0, -1.2, 0.3, 0], translateY: [0, -0.9, 0.2, 0], scale: [1, 1.08, 0.97, 1], rotate: [0, -5, 1.5, 0] },
    { duration: τmid },
  );

  const reply = el.querySelector("g");
  animate(
    reply,
    { translateX: [0, -0.3, 1.3, -0.3, 0], translateY: [0, -0.2, 0.7, -0.1, 0], scale: [1, 0.98, 1.09, 0.98, 1], rotate: [0, -1, 4.5, -1, 0] },
    { duration: τmax },
  );
}
