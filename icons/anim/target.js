import { animate, stagger, τmid, τmin } from "../motion.js";

export default function (el) {
  const bullseye = el.querySelector('circle[r="2"]');
  animate(bullseye, { scale: [1, 1.45, 0.9, 1] }, { duration: τmid });

  const rings = [el.querySelector('circle[r="6"]'), el.querySelector('circle[r="10"]')];
  animate(rings, { scale: [1, 1.12, 0.94, 1] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
