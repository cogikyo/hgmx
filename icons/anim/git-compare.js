import { animate, stagger, τmax } from "../motion.js";

export default function (el) {
  const left = el.querySelector("g.left");
  animate(left, { translateX: [0, -1, 0.35, 0] }, { duration: τmax });

  const right = el.querySelector("g.right");
  animate(right, { translateX: [0, 1, -0.35, 0] }, { duration: τmax });

  const commits = [el.querySelector('circle[cx="6"]'), el.querySelector('circle[cx="18"]')];
  animate(commits, { scale: [1, 1.2, 0.95, 1] }, { duration: 0.3, delay: stagger(0.12) });
}
