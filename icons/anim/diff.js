import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const plus = el.querySelectorAll('path[d="M12 3v14"], path[d="M5 10h14"]');
  animate(plus, { scale: [1, 0.8, 0.94, 1], translateY: [0, -0.8, 0], rotate: [0, 180] }, { duration: τmid });

  const minus = el.querySelector('path[d="M5 21h14"]');
  animate(minus, { scaleX: [1, 0.78, 1.12, 1] }, { duration: τmid, delay: τmin });
}
