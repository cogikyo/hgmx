import { animate, τmax } from "../motion.js";

export default function (el) {
  const top = el.querySelector('path[d="M3 9h18"]');
  animate(top, { translateY: [0, -1.4, 0.4, 0] }, { duration: τmax });

  const bot = el.querySelector('path[d="M3 15h18"]');
  animate(bot, { translateY: [0, 1.4, -0.4, 0] }, { duration: τmax });

  const [topFill, mid, bottomFill] = el.querySelectorAll('path[stroke="none"]');
  animate([topFill, bottomFill], { scaleY: [1, 0.73, 1.08, 1] }, { duration: τmax });

  animate(mid, { scaleY: [1, 1.62, 0.82, 1] }, { duration: τmax });
}
