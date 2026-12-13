import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g");
  animate(page, { scaleY: [1, 0.93, 1.06, 1], scaleX: [1, 1.05, 0.97, 1] }, { duration: τmax });

  const letter = el.querySelectorAll('path[d^="M9 13"], path[d="M12 12v6"]');
  animate(letter, { scaleY: [1, 1.18, 0.94, 1] }, { duration: τmid, delay: τmin });

  const foot = el.querySelector('path[d="M11 18h2"]');
  animate(foot, { scaleX: [1, 1.25, 0.95, 1] }, { duration: τmin, delay: τmid });
}
