import { animate, stagger } from "../motion.js";

export default function (el) {
  const finders = el.querySelectorAll("rect");
  animate(finders, { scale: [1, 0.84, 1.12, 1] }, { duration: 0.3, delay: stagger(0.06) });

  const bits = ["M12 3h", "M12 7v", "M3 12h", "M16 12h", "M21 12v", "M21 16h", "M12 16v", "M12 21v", "M21 21v"].map((d) => el.querySelector(`path[d^="${d}"]`));
  animate(bits, { scale: [1, 0.72, 1.16, 1] }, { duration: 0.3, delay: stagger(0.03) });
}
