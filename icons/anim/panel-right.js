import { animate, τmax } from "../motion.js";

const tucked = 'path("M 17.5 3 C 17.5 3 19 3 19 3 C 20.105 3 21 3.895 21 5 C 21 5 21 19 21 19 C 21 20.105 20.105 21 19 21 C 19 21 17.5 21 17.5 21 C 17.5 21 17.5 3 17.5 3 Z")';
const wide = 'path("M 14 3 C 14 3 19 3 19 3 C 20.105 3 21 3.895 21 5 C 21 5 21 19 21 19 C 21 20.105 20.105 21 19 21 C 19 21 14 21 14 21 C 14 21 14 3 14 3 Z")';

export default function (el) {
  const divider = el.querySelector('path[d="M15 3v18"]');
  animate(divider, { translateX: [0, 2.5, -1, 0] }, { duration: τmax });

  const fill = el.querySelector('path[stroke="none"]');
  const rest = `path("${fill.getAttribute("d")}")`;
  animate(fill, { d: [rest, tucked, wide, rest] }, { duration: τmax });
}
