import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const tile = el.querySelector("g.tile");
  animate(tile, { translateY: [0, -1, 1, 0], scaleY: [1, 1.06, 0.95, 1] }, { duration: τmax });

  const up = el.querySelector("g.up");
  animate(up, { translateY: [0, -1.5, 0.4, 0] }, { duration: τmid });

  const down = el.querySelector("g.down");
  animate(down, { translateY: [0, 1.5, -0.4, 0] }, { duration: τmid, delay: τmin });
}
