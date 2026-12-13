import { animate, stagger, τmax, τmid } from "../motion.js";

export default function (el) {
  const stops = [el.querySelector('circle[cx="6"]'), el.querySelector('circle[cx="18"]')];
  animate(stops, { scale: [1, 1.28, 0.94, 1] }, { duration: τmid, delay: stagger(0.15) });

  const path = el.querySelector("path");
  animate(path, { scaleX: [1, 1.04, 0.98, 1], scaleY: [1, 0.96, 1.03, 1] }, { duration: τmax });
}
