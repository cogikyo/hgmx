import { animate, τmax } from "../motion.js";

export default function (el) {
  const [se, sw, ne, nw] = el.querySelectorAll("g");
  animate(se, { translateX: [0, -1.3, 0.4, 0], translateY: [0, -1.3, 0.4, 0] }, { duration: τmax });
  animate(sw, { translateX: [0, 1.3, -0.4, 0], translateY: [0, -1.3, 0.4, 0] }, { duration: τmax });
  animate(ne, { translateX: [0, -1.3, 0.4, 0], translateY: [0, 1.3, -0.4, 0] }, { duration: τmax });
  animate(nw, { translateX: [0, 1.3, -0.4, 0], translateY: [0, 1.3, -0.4, 0] }, { duration: τmax });
}
