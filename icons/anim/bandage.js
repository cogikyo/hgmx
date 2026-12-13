import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const bandage = el.querySelector("g");
  animate(bandage, { scaleX: [1, 1.12, 0.94, 1], scaleY: [1, 0.94, 1.04, 1] }, { duration: τmax });

  const holes = el.querySelectorAll('path[d$="h.01"]');
  animate(holes, { scale: [1, 1.5, 1] }, { duration: 0.3, delay: stagger(0.06) });
}
