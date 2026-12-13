import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const nodes = [el.querySelector('rect[x="9"]'), el.querySelector('rect[x="2"]'), el.querySelector('rect[x="16"]')];
  animate(nodes, { scale: [1, 1.26, 0.92, 1], translateY: [0, -0.8, 0] }, { duration: 0.3, delay: stagger(0.06) });

  const links = el.querySelectorAll("path");
  animate(links, { scaleX: [1, 1.06, 0.97, 1] }, { duration: τmax });
}
