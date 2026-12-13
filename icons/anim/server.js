import { animate, stagger, τmin } from "../motion.js";

export default function (el) {
  const racks = el.querySelectorAll("g");
  animate(racks, { translateX: [0, 1.8, -0.5, 0], scaleX: [1, 1.04, 0.99, 1] }, { duration: 0.3, delay: stagger(0.09) });

  const lights = el.querySelectorAll("line");
  animate(lights, { scale: [1, 1.75, 1] }, { duration: 0.3, delay: stagger(0.09, { startDelay: τmin }) });
}
