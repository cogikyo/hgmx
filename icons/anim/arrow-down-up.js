import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const down = el.querySelector("g.down");
  animate(down, { translateY: [0, 3.5, -1, 0] }, { duration: τmid });

  const up = el.querySelector("g.up");
  animate(up, { translateY: [0, -3.5, 1, 0] }, { duration: τmid, delay: τmin });

  const fill = el.querySelector('path[stroke="none"]');
  animate(fill, { translateY: [0, 1.8, -1.8, 0] }, { duration: τmax });
}
