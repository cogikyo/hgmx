import { animate, stagger, τmax, τmid, τmin } from "../motion.js";

export default function (el) {
  const lid = el.querySelector("g.lid");
  animate(lid, { translateY: [0, -2.5, 0], rotate: [0, -15, 0] }, { duration: τmax });

  const bin = el.querySelector("g.bin");
  animate(bin, { translateY: [0, 0.5, -0.2, 0] }, { duration: τmin, delay: τmid });

  const slats = el.querySelectorAll('path[d$="v6"]');
  animate(slats, { scaleY: [1, 0.72, 1.08, 1] }, { duration: τmin, delay: stagger(0.06, { startDelay: τmid }) });
}
