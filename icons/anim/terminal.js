import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const prompt = el.querySelector('path[d^="m4 17"]');
  animate(prompt, { translateX: [0, 2.5, -0.6, 0] }, { duration: τmid });

  const cursor = el.querySelector('path[d^="M12 19"]');
  animate(cursor, { scaleX: [1, 0.35, 1.15, 1] }, { duration: τmin, delay: τmid });
}
