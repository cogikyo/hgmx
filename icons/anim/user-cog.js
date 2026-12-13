import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const gearGroup = el.querySelector("g.gear");
  animate(gearGroup, { rotate: [0, 360], scale: [1, 0.92, 1.08, 1] }, { duration: τmax });

  const body = el.querySelector("g.body");
  animate(body, { translateY: [0, 0.8, -0.3, 0] }, { duration: τmax });

  const head = el.querySelector('circle[cx="9"]');
  animate(head, { translateY: [0, -1.8, 0.4, 0] }, { duration: τmid, delay: τmin });
}
