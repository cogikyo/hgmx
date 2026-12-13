import { animate, τmax } from "../motion.js";

export default function (el) {
  const hooks = el.querySelector("g");
  animate(hooks, { rotate: [0, 360], scale: [1, 0.86, 1.05, 1] }, { duration: τmax });
}
