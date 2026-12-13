import { animate, τmax } from "../motion.js";

const tucked = 'path("M 5 3 C 5 3 19 3 19 3 C 20.105 3 21 3.895 21 5 C 21 5 21 6.5 21 6.5 C 21 6.5 3 6.5 3 6.5 C 3 6.5 3 5 3 5 C 3 3.895 3.895 3 5 3 Z")';
const wide = 'path("M 5 3 C 5 3 19 3 19 3 C 20.105 3 21 3.895 21 5 C 21 5 21 10 21 10 C 21 10 3 10 3 10 C 3 10 3 5 3 5 C 3 3.895 3.895 3 5 3 Z")';

export default function (el) {
  const divider = el.querySelector('path[d="M3 9h18"]');
  animate(divider, { translateY: [0, -2.5, 1, 0] }, { duration: τmax });

  const fill = el.querySelector('path[stroke="none"]');
  const rest = `path("${fill.getAttribute("d")}")`;
  animate(fill, { d: [rest, tucked, wide, rest] }, { duration: τmax });
}
