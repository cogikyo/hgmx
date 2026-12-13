import { animate, τmax } from "../motion.js";

export default function (el) {
  const pages = el.querySelector("g");
  animate(pages, { scaleX: [1, 0.72, 1.1, 1], scaleY: [1, 1.04, 0.98, 1] }, { duration: τmax });

  const spine = el.querySelector('path[d^="M12 5"]');
  animate(spine, { scaleY: [1, 1.04, 0.98, 1] }, { duration: τmax });
}
