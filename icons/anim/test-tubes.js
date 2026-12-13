import { animate, τmax } from "../motion.js";

const sloshLL = 'path("M 4 15.55 C 4 15.55 9 16.45 9 16.45 C 9 16.45 9 19.5 9 19.5 C 9 20.881 7.881 22 6.5 22 C 5.119 22 4 20.881 4 19.5 C 4 19.5 4 15.55 4 15.55 Z")';
const sloshLR = 'path("M 4 16.35 C 4 16.35 9 15.65 9 15.65 C 9 15.65 9 19.5 9 19.5 C 9 20.881 7.881 22 6.5 22 C 5.119 22 4 20.881 4 19.5 C 4 19.5 4 16.35 4 16.35 Z")';
const sloshLL2 = 'path("M 4 15.8 C 4 15.8 9 16.2 9 16.2 C 9 16.2 9 19.5 9 19.5 C 9 20.881 7.881 22 6.5 22 C 5.119 22 4 20.881 4 19.5 C 4 19.5 4 15.8 4 15.8 Z")';

const sloshRL = 'path("M 15 15.55 C 15 15.55 20 16.45 20 16.45 C 20 16.45 20 19.5 20 19.5 C 20 20.881 18.881 22 17.5 22 C 16.119 22 15 20.881 15 19.5 C 15 19.5 15 15.55 15 15.55 Z")';
const sloshRR = 'path("M 15 16.35 C 15 16.35 20 15.65 20 15.65 C 20 15.65 20 19.5 20 19.5 C 20 20.881 18.881 22 17.5 22 C 16.119 22 15 20.881 15 19.5 C 15 19.5 15 16.35 15 16.35 Z")';
const sloshRL2 = 'path("M 15 15.8 C 15 15.8 20 16.2 20 16.2 C 20 16.2 20 19.5 20 19.5 C 20 20.881 18.881 22 17.5 22 C 16.119 22 15 20.881 15 19.5 C 15 19.5 15 15.8 15 15.8 Z")';

export default function (el) {
  const tubes = el.querySelectorAll("g");
  animate(tubes, { rotate: [0, -10, 8, -4, 0] }, { duration: τmax });

  const liquids = el.querySelectorAll('path[d^="M9 16"], path[d^="M20 16"]');
  animate(liquids, { rotate: [0, 8, -6, 3, 0] }, { duration: τmax });

  const [fillL, fillR] = el.querySelectorAll('path[stroke="none"]');
  const restL = `path("${fillL.getAttribute("d")}")`;
  animate(fillL, { d: [restL, sloshLL, sloshLR, sloshLL2, restL] }, { duration: τmax });

  const restR = `path("${fillR.getAttribute("d")}")`;
  animate(fillR, { d: [restR, sloshRL, sloshRR, sloshRL2, restR] }, { duration: τmax });
}
