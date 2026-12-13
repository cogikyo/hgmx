import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const core = el.querySelector("circle");
  animate(core, { scale: [1, 0.88, 1.16, 1] }, { duration: τmax });

  const ring = el.querySelector("g.rays");
  animate(ring, { rotate: [0, 20, -6, 0] }, { duration: τmax });

  const rays = ["M12 2", "m19.07", "M20 12", "m17.66", "M12 20", "m6.34", "M2 12", "m4.93"].map((d) =>
    el.querySelector(`path[d^="${d}"]`),
  );
  animate(rays, { scale: [1, 1.4, 0.9, 1] }, { duration: 0.3, delay: stagger(0.03) });
}
