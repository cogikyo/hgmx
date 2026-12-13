import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const dome = el.querySelector("g.dome");
  animate(dome, { scaleY: [1, 1.08, 0.96, 1], scaleX: [1, 0.96, 1.04, 1] }, { duration: τmax });

  const rays = ["M2 12h", "m4.929 ", "M12 2v", "M18.5 ", "M21 12h"].map((d) => el.querySelector(`path[d^="${d}"]`));
  animate(rays, { scale: [1, 1.55, 0.85, 1] }, { duration: 0.3, delay: stagger(0.06) });
}
