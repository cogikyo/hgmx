import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const drive = el.querySelector("g");
  animate(drive, { translateY: [0, 1.4, -0.4, 0], scaleX: [1, 1.03, 0.99, 1] }, { duration: τmax });

  const lights = [el.querySelector('path[d="M6 16h.01"]'), el.querySelector('path[d="M10 16h.01"]')];
  animate(lights, { scale: [1, 1.75, 1] }, { duration: 0.3, delay: stagger(0.09, { startDelay: τmin }) });
}
