import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const moon = el.querySelector("g.moon");
  animate(moon, { rotate: [0, -16, 8, 0], scale: [1, 0.92, 1.05, 1] }, { duration: τmax });

  const sun = el.querySelector('path[d^="M16 12"]');
  animate(sun, { scale: [1, 1.1, 0.96, 1] }, { duration: τmax });

  const rays = ["M12 2", "m19 5", "M20 12"].map((d) => el.querySelector(`path[d^="${d}"]`));
  animate(rays, { scale: [1, 1.45, 0.9, 1] }, { duration: 0.3, delay: stagger(0.06) });
}
