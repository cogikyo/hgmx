import { animate, τmax, τmid } from "../motion.js";

export default function (el) {
  const envelope = el.querySelector("g.mail");
  animate(envelope, { translateX: [0, -1.2, 0.3, 0], translateY: [0, -0.8, 0.2, 0], rotate: [0, -3.5, 1.5, 0] }, { duration: τmax });

  const flap = el.querySelector('path[d^="m22 7"]');
  animate(flap, { scaleY: [1, 0.72, 1.06, 1] }, { duration: τmid });

  const bars = [el.querySelector('path[d^="m21.5"]'), el.querySelector('path[d^="m16.5"]')];
  animate(bars, { scale: [1, 0.72, 1.06, 1], rotate: [0, 180] }, { duration: 0.3 });
}
