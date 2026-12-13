import { animate, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const phone = el.querySelector("g");
  animate(phone, { rotate: [0, -10, 10, -6, 0] }, { duration: τmax });

  const button = el.querySelector('path[d="M12 18h.01"]');
  animate(button, { scale: [1, 1.5, 0.9, 1] }, { duration: τmin, delay: τmid });
}
