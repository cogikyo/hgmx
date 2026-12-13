import { animate, τmax, τmid } from "../motion.js";

export default function (el) {
  const field = el.querySelector("g.field");
  animate(field, { scaleX: [1, 1.05, 0.98, 1] }, { duration: τmid });

  const caret = el.querySelector("g.caret");
  animate(caret, { translateX: [0, 1.4, -0.4, 0], scaleY: [1, 0.88, 1.08, 1] }, { duration: τmax });
}
