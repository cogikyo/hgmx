import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const racks = el.querySelectorAll("g.rack");
  animate(racks, { translateX: [0, 0.9, -0.3, 0] }, { duration: 0.3, delay: stagger(0.09) });

  const gear = el.querySelector("g.gear");
  animate(gear, { scale: [1, 0.9, 1.05, 1], rotate: [0, 360] }, { duration: τmax });

  const lights = el.querySelectorAll('path[d$="h.01"]');
  animate(lights, { scale: [1, 1.75, 1] }, { duration: 0.3, delay: stagger(0.09, { startDelay: τmin }) });
}
