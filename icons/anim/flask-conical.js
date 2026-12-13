import { animate, τmax } from "../motion.js";

const sloshL = 'path("M 7.055 13.9 C 7.055 13.9 18.148 16.1 18.148 16.1 C 18.148 16.1 19.755 19.04 19.755 19.04 C 20.484 20.373 19.519 22.000 18 22 C 18 22 6 22 6 22 C 4.481 22.000 3.516 20.373 4.245 19.04 C 4.245 19.04 7.055 13.9 7.055 13.9 Z")';
const sloshR = 'path("M 5.961 15.9 C 5.961 15.9 17.055 14.1 17.055 14.1 C 17.055 14.1 19.755 19.04 19.755 19.04 C 20.484 20.373 19.519 22.000 18 22 C 18 22 6 22 6 22 C 4.481 22.000 3.516 20.373 4.245 19.04 C 4.245 19.04 5.961 15.9 5.961 15.9 Z")';
const sloshL2 = 'path("M 6.672 14.6 C 6.672 14.6 17.765 15.4 17.765 15.4 C 17.765 15.4 19.755 19.04 19.755 19.04 C 20.484 20.373 19.519 22.000 18 22 C 18 22 6 22 6 22 C 4.481 22.000 3.516 20.373 4.245 19.04 C 4.245 19.04 6.672 14.6 6.672 14.6 Z")';

export default function (el) {
  const flask = el.querySelector("g");
  animate(flask, { rotate: [0, -10, 8, -4, 0] }, { duration: τmax });

  const liquid = el.querySelector('path[d^="M6.453"]');
  animate(liquid, { rotate: [0, 8, -6, 3, 0] }, { duration: τmax });

  const fill = el.querySelector('path[stroke="none"]');
  const rest = `path("${fill.getAttribute("d")}")`;
  animate(fill, { d: [rest, sloshL, sloshR, sloshL2, rest] }, { duration: τmax });
}
