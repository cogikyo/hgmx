import { animate, stagger } from "../motion.js";

export default function (el) {
  const waves = [el.querySelector("circle"), ...el.querySelectorAll("g")];
  animate(waves, { scale: [1, 1.22, 0.94, 1] }, { duration: 0.3, delay: stagger(0.09) });
}
