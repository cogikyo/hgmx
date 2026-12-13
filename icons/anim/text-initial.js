import { animate, stagger, τmid, τmin } from "../motion.js";

export default function (el) {
  const initial = el.querySelector("g");
  animate(initial, { scale: [1, 1.18, 0.95, 1] }, { duration: τmid });

  const lines = ["M15 5h6", "M15 12h6", "M3 19h18"].map((d) => el.querySelector(`path[d="${d}"]`));
  animate(lines, { translateX: [0, 2, -0.5, 0] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
