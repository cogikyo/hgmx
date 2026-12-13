import { animate, τmax } from "../motion.js";

export default function (el) {
  const moons = el.querySelector("g.moons");
  animate(moons, { rotate: [0, 360] }, { duration: τmax });

  const planet = el.querySelector("g.planet");
  animate(planet, { scale: [1, 0.72, 1.12, 1] }, { duration: τmax });
}
