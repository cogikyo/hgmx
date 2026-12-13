import { animate, τmax } from "../motion.js";

const sloshL = 'path("M 9.5 15.55 C 9.5 15.55 14.5 16.45 14.5 16.45 C 14.5 16.45 14.5 19.5 14.5 19.5 C 14.5 20.881 13.381 22 12 22 C 10.619 22 9.5 20.881 9.5 19.5 C 9.5 19.5 9.5 15.55 9.5 15.55 Z")';
const sloshR = 'path("M 9.5 16.35 C 9.5 16.35 14.5 15.65 14.5 15.65 C 14.5 15.65 14.5 19.5 14.5 19.5 C 14.5 20.881 13.381 22 12 22 C 10.619 22 9.5 20.881 9.5 19.5 C 9.5 19.5 9.5 16.35 9.5 16.35 Z")';
const sloshL2 = 'path("M 9.5 15.8 C 9.5 15.8 14.5 16.2 14.5 16.2 C 14.5 16.2 14.5 19.5 14.5 19.5 C 14.5 20.881 13.381 22 12 22 C 10.619 22 9.5 20.881 9.5 19.5 C 9.5 19.5 9.5 15.8 9.5 15.8 Z")';

export default function (el) {
  const tube = el.querySelector("g");
  animate(tube, { rotate: [0, -10, 8, -4, 0] }, { duration: τmax });

  const liquid = el.querySelector('path[d^="M14.5 16"]');
  animate(liquid, { rotate: [0, 8, -6, 3, 0] }, { duration: τmax });

  const fill = el.querySelector('path[stroke="none"]');
  const rest = `path("${fill.getAttribute("d")}")`;
  animate(fill, { d: [rest, sloshL, sloshR, sloshL2, rest] }, { duration: τmax });
}
