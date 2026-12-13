import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const second = el.querySelector("g.second");
  animate(second, { translateX: [0, 2.2, -0.4, 0], translateY: [0, -0.8, 0.2, 0] }, { duration: τmax });

  const mainBody = el.querySelector("g.main");
  animate(mainBody, { translateY: [0, 0.8, -0.3, 0] }, { duration: τmax });

  const mainHead = el.querySelector("circle");
  animate(mainHead, { translateY: [0, -1.8, 0.4, 0] }, { duration: τmid, delay: τmin });
}
