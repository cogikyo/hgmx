import { animate, stagger, τmax, τmin } from "../motion.js";

export default function (el) {
  const walls = el.querySelector("g");
  animate(walls, { scaleY: [1, 1.07, 0.96, 1], scaleX: [1, 0.97, 1.02, 1] }, { duration: τmax });

  const windows = ["M8", "M12", "M16"].map((x) => el.querySelector(`path[d="${x} 16h.01"]`));
  animate(windows, { scale: [1, 1.75, 1] }, { duration: 0.3, delay: stagger(0.06, { startDelay: τmin }) });
}
