import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const page = el.querySelector("g");
  animate(page, { translateY: [0, -1.6, 0.5, 0], scale: [1, 0.95, 1.05, 1] }, { duration: τmax });

  const prompt = el.querySelector('path[d^="m8 16"]');
  animate(prompt, { translateX: [0, 2, -0.5, 0] }, { duration: τmid });

  const cursor = el.querySelector('path[d="M12 18h4"]');
  animate(cursor, { scaleX: [1, 0.35, 1.15, 1] }, { duration: τmin, delay: τmid });
}
