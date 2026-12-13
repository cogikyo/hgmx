import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const rule = el.querySelector('path[d="M3 12h18"]');
  animate(rule, { scaleX: [1, 0.84, 1.08, 1] }, { duration: τmax });

  const up = el.querySelector("g.up");
  animate(up, { translateY: [0, -2, 0.4, 0] }, { duration: τmid, delay: τmin });

  const down = el.querySelector("g.down");
  animate(down, { translateY: [0, 2, -0.4, 0] }, { duration: τmid, delay: τmin });
}
