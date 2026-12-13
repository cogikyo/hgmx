import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const button = el.querySelector('path[d="M10 2h4"]');
  animate(button, { translateY: [0, 1.5, 0] }, { duration: τmin });

  const body = el.querySelectorAll('g.body, path[d="M12 12v-2"]');
  animate(body, { rotate: [0, 10, -7, 3, 0] }, { duration: τmax });

  const slash = el.querySelector('path[d="m2 2 20 20"]');
  animate(slash, { scale: [1, 1.08, 0.96, 1] }, { duration: τmid, delay: τmin });
}
