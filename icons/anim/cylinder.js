import { animate, τmax } from "../motion.js";

export default function (el) {
  const lid = el.querySelector("ellipse");
  animate(lid, { translateY: [0, -1.5, 0.3, 0] }, { duration: τmax });

  const body = el.querySelector("g.body");
  animate(body, { scaleX: [1, 1.04, 0.98, 1], translateY: [0, 0.6, -0.2, 0] }, { duration: τmax });
}
