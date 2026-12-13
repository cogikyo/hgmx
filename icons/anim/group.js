import { animate, τmid, τmin } from "../motion.js";

export default function (el) {
  const press = { duration: τmid };
  animate(el.querySelector("g.top"), { translateX: [0, -0.5, 0], translateY: [0, -0.5, 0] }, press);
  animate(el.querySelector("g.bottom"), { translateX: [0, 0.5, 0], translateY: [0, 0.5, 0] }, press);

  const corners = el.querySelector("g.corners");
  animate(corners, { scale: [1, 1.06, 0.95, 1] }, { duration: τmid, delay: τmin });
}
