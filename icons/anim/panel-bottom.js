import { animate, τmax } from "../motion.js";

const tucked = 'path("M 3 17.5 C 3 17.5 21 17.5 21 17.5 C 21 17.5 21 19 21 19 C 21 20.105 20.105 21 19 21 C 19 21 5 21 5 21 C 3.895 21 3 20.105 3 19 C 3 19 3 17.5 3 17.5 Z")';
const wide = 'path("M 3 14 C 3 14 21 14 21 14 C 21 14 21 19 21 19 C 21 20.105 20.105 21 19 21 C 19 21 5 21 5 21 C 3.895 21 3 20.105 3 19 C 3 19 3 14 3 14 Z")';

export default function (el) {
  const divider = el.querySelector('path[d="M3 15h18"]');
  animate(divider, { translateY: [0, 2.5, -1, 0] }, { duration: τmax });

  const fill = el.querySelector('path[stroke="none"]');
  const rest = `path("${fill.getAttribute("d")}")`;
  animate(fill, { d: [rest, tucked, wide, rest] }, { duration: τmax });
}
