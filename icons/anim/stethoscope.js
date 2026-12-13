import { animate, τmax, τmid } from "../motion.js";

export default function (el) {
  const binaural = el.querySelector("g.binaural");
  animate(binaural, { scaleX: [1, 0.94, 1.03, 1] }, { duration: τmid });

  const tube = el.querySelector("g.tube");
  animate(tube, { rotate: [0, -8, 5, 0] }, { duration: τmax });

  const chest = el.querySelector("circle");
  animate(chest, { scale: [1, 1.22, 0.94, 1.14, 1] }, { duration: τmax });
}
