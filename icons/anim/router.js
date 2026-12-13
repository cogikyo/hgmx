import { animate, stagger, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const body = el.querySelector("g");
  animate(body, { translateY: [0, 0.7, -0.2, 0] }, { duration: τmax });

  const waves = [el.querySelector('path[d^="M17.84"]'), el.querySelector('path[d^="M20.66"]')];
  animate(waves, { translateY: [0, -1, 0.2, 0], scale: [1, 1.1, 0.97, 1] }, { duration: 0.3, delay: stagger(0.03) });

  const leds = el.querySelectorAll('path[d^="M6.01"], path[d^="M10.01"]');
  animate(leds, { scale: [1, 1.45, 0.85, 1] }, { duration: τmin, delay: τmid });
}
