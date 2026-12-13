import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const envelope = el.querySelector("g");
  animate(envelope, { translateY: [0, -1.6, 0.4, 0], rotate: [0, -4, 1.5, 0] }, { duration: τmax });

  const flap = el.querySelector('path[d^="m22 7"]');
  animate(flap, { scaleY: [1, 0.55, 1.08, 1] }, { duration: τmid, delay: τmin });
}
