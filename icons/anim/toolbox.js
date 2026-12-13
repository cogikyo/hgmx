import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const box = el.querySelector("g");
  animate(box, { translateY: [0, -1.8, 0.5, 0], scaleY: [1, 1.04, 0.96, 1] }, { duration: τmax });

  const latches = el.querySelectorAll('path[d="M8 12v4"], path[d="M16 12v4"]');
  animate(latches, { scaleY: [1, 0.65, 1.2, 1] }, { duration: 0.3, delay: stagger(0.09, { startDelay: τmin }) });
}
