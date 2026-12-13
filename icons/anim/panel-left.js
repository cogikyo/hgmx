import { animate, τmax } from "../motion.js";

const tucked = 'path("M 5 3 C 5 3 6.5 3 6.5 3 C 6.5 3 6.5 21 6.5 21 C 6.5 21 5 21 5 21 C 3.895 21 3 20.105 3 19 C 3 19 3 5 3 5 C 3 3.895 3.895 3 5 3 Z")';
const wide = 'path("M 5 3 C 5 3 10 3 10 3 C 10 3 10 21 10 21 C 10 21 5 21 5 21 C 3.895 21 3 20.105 3 19 C 3 19 3 5 3 5 C 3 3.895 3.895 3 5 3 Z")';

export default function (el) {
  const divider = el.querySelector('path[d="M9 3v18"]');
  animate(divider, { translateX: [0, -2.5, 1, 0] }, { duration: τmax });

  const fill = el.querySelector('path[stroke="none"]');
  const rest = `path("${fill.getAttribute("d")}")`;
  animate(fill, { d: [rest, tucked, wide, rest] }, { duration: τmax });
}
