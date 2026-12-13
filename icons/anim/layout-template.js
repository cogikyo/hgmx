import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const header = el.querySelector('rect[width="18"]');
  animate(header, { scaleY: [1, 0.85, 1.08, 1], translateY: [0, -0.6, 0.2, 0] }, { duration: τmid });

  const main = el.querySelector('rect[width="9"]');
  animate(main, { translateX: [0, -1, 0.3, 0], scaleX: [1, 1.08, 0.97, 1] }, { duration: τmid, delay: τmin });

  const side = el.querySelector('rect[width="5"]');
  animate(side, { translateX: [0, 1, -0.3, 0], scaleY: [1, 1.12, 0.96, 1] }, { duration: τmid, delay: τmin });
}
