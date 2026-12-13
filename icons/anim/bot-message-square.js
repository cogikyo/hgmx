import { animate, stagger, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const bot = el.querySelector("g");
  animate(bot, { scale: [1, 0.93, 1.07, 1], rotate: [0, 4, -2, 0] }, { duration: τmax });

  const antenna = el.querySelector('path[d^="M12 6V2"]');
  animate(antenna, { rotate: [0, 14, -8, 0] }, { duration: τmid, delay: τmin });

  const eyes = [el.querySelector('path[d="M9 11v2"]'), el.querySelector('path[d="M15 11v2"]')];
  animate(eyes, { translateY: [0, -1.6, 0.4, 0] }, { duration: 0.3, delay: stagger(0.06) });
}
