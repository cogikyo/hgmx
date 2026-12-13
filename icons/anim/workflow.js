import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const source = el.querySelector('rect[x="3"]');
  animate(source, { scale: [1, 1.16, 0.96, 1] }, { duration: τmid });

  const link = el.querySelector("path");
  animate(link, { scale: [1, 1.06, 0.98, 1] }, { duration: τmid, delay: τmin });

  const target = el.querySelector('rect[x="13"]');
  animate(target, { scale: [1, 1.25, 1] }, { duration: τmin, delay: τmid });
}
