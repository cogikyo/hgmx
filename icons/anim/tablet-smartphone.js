import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const tablet = el.querySelector("g.tablet");
  animate(tablet, { translateX: [0, 0.6, 0.4, 0], translateY: [0, -0.6, -0.4, 0] }, { duration: τmax });

  const phone = el.querySelector("g.phone");
  animate(phone, { rotate: [0, -9, 5, -4, 0] }, { duration: τmax });

  const button = el.querySelector('path[d="M8 18h.01"]');
  animate(button, { scale: [1, 1.5, 0.9, 1] }, { duration: τmin, delay: τmid });
}
