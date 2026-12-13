import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const plug = el.querySelectorAll('path:not([d^="m18 3"])');
  animate(plug, { translateX: [0, 0.9, -0.4, 0], translateY: [0, -0.9, 0.4, 0] }, { duration: τmid });

  const bolt = el.querySelector('path[d^="m18 3"]');
  animate(bolt, { translateX: [0, 0.9, -0.5, 0], translateY: [0, -0.9, 0.5, 0], scale: [1, 1.18, 0.94, 1] }, { duration: τmid, delay: τmin });
}
