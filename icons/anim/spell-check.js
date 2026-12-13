import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const letter = el.querySelector("g");
  animate(letter, { scale: [1, 1.08, 0.97, 1], translateY: [0, -1, 0.2, 0] }, { duration: τmid });

  const tick = el.querySelector('path[d^="m20 15"]');
  animate(tick, { scale: [1, 1.32, 0.92, 1], translateY: [0, -1.5, 0.4, 0] }, { duration: τmid, delay: τmin });
}
