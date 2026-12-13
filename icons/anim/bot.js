import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const bot = el.querySelector("g");
  animate(bot, { translateY: [0, -1.2, 0.4, 0], rotate: [0, -3, 2, 0] }, { duration: τmax });

  const antenna = el.querySelector('path[d^="M12 8V4"]');
  animate(antenna, { rotate: [0, -14, 10, -4, 0] }, { duration: τmid, delay: τmin });

  const eyes = el.querySelectorAll('path[d$="v2"]');
  animate(eyes, { scaleY: [1, 0.15, 1] }, { duration: τmin, delay: τmid });
}
