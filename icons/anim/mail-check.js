import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const envelope = el.querySelector("g.mail");
  animate(envelope, { translateY: [0, -1.2, 0.3, 0] }, { duration: τmid });

  const flap = el.querySelector('path[d^="m22 7"]');
  animate(flap, { scaleY: [1, 0.65, 1.06, 1] }, { duration: τmid });

  const tick = el.querySelector('path[d^="m16 19"]');
  animate(tick, { scale: [1, 0.85, 1.24, 1] }, { duration: τmid, delay: τmin });
}
