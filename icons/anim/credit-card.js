import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const card = el.querySelector("g");
  animate(card, { translateX: [0, 3.5, -1.5, 0], rotate: [0, -3, 1.5, 0] }, { duration: τmax });

  const chip = el.querySelector('path[d="M6 14h2"]');
  animate(chip, { scale: [1, 1.35, 0.92, 1] }, { duration: τmin, delay: τmid });
}
