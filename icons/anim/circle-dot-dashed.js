import { animate, stagger, τmid, τmin } from "../motion.js";

export default function (el) {
  const dashes = ["M10.1", "M17.6", "M21.8", "M20.2", "M13.9", "M6.", "M2.18", "M3.7"].map((d) => el.querySelector(`path[d^="${d}"]`));
  animate(dashes, { scale: [1, 1.1, 0.92, 1] }, { duration: 0.3, delay: stagger(0.03) });

  const dot = el.querySelector("g.dot");
  animate(dot, { scale: [1, 1.45, 0.92, 1] }, { duration: τmid, delay: τmin });
}
