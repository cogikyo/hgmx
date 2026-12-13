import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const key = el.querySelector("g");
  animate(
    key,
    { rotate: [0, -14, 10, -4, 0], translateX: [0, -1.4, 0.5, 0], translateY: [0, 1.4, -0.5, 0] },
    { duration: τmax },
  );

  const hole = el.querySelector("circle");
  animate(hole, { scale: [1, 1.35, 1] }, { duration: τmin, delay: τmid });
}
