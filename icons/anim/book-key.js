import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const book = el.querySelector("g.book");
  animate(book, { translateY: [0, 0.8, -0.3, 0] }, { duration: τmid, delay: τmin });

  const key = el.querySelector("g.key");
  animate(key, { rotate: [0, 14, -8, 4, 0], translateY: [0, -1.6, 0.4, 0] }, { duration: τmax });
}
