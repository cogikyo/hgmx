import { animate, stagger, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const body = el.querySelector("g");
  animate(body, { translateY: [0, -1.4, 0.4, 0], scale: [1, 0.95, 1.04, 1] }, { duration: τmax });

  const keys = ["M8 10", "M12 10", "M16 10", "M8 14", "M12 14", "M8 18", "M12 18"].map((d) => el.querySelector(`path[d^="${d}"]`));
  keys.push(el.querySelector('line[y1="14"]'));
  animate(keys, { scale: [1, 1.55, 0.85, 1] }, { duration: 0.3, delay: stagger(0.03) });

  const display = el.querySelector('line[y1="6"]');
  animate(display, { scaleX: [1, 0.7, 1.1, 1] }, { duration: τmin, delay: τmid });
}
