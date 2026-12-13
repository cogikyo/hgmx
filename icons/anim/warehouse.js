import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const building = el.querySelector("g.building");
  animate(building, { scaleY: [1, 1.04, 0.98, 1] }, { duration: τmax });

  const slats = el.querySelectorAll('path[d="M6 13h12"], path[d="M6 17h12"]');
  animate(slats, { translateY: [0, -2, 0.4, 0] }, { duration: 0.3, delay: stagger(0.09) });
}
