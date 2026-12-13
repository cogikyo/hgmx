import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const core = el.querySelector('rect[x="8"]');
  animate(core, { scale: [1, 0.85, 1.15, 1] }, { duration: τmax });

  const pinsV = el.querySelectorAll("g.pins-v");
  animate(pinsV, { scaleY: [1, 1.45, 0.9, 1] }, { duration: τmid });

  const pinsH = el.querySelectorAll("g.pins-h");
  animate(pinsH, { scaleX: [1, 1.45, 0.9, 1] }, { duration: τmid, delay: τmin });
}
