import { animate, τmax } from "../motion.js";

const tucked = 'path("M 5 3 C 5 3 19 3 19 3 C 20.105 3 21 3.895 21 5 C 21 5 21 7 21 7 C 21 7 7 7 7 7 C 7 7 7 21 7 21 C 7 21 5 21 5 21 C 3.895 21 3 20.105 3 19 C 3 19 3 5 3 5 C 3 3.895 3.895 3 5 3 Z")';
const wide = 'path("M 5 3 C 5 3 19 3 19 3 C 20.105 3 21 3.895 21 5 C 21 5 21 9.8 21 9.8 C 21 9.8 9.8 9.8 9.8 9.8 C 9.8 9.8 9.8 21 9.8 21 C 9.8 21 5 21 5 21 C 3.895 21 3 20.105 3 19 C 3 19 3 5 3 5 C 3 3.895 3.895 3 5 3 Z")';

export default function (el) {
  const top = el.querySelector('path[d="M3 9h18"]');
  animate(top, { translateY: [0, -2, 0.8, 0] }, { duration: τmax });

  const left = el.querySelector('path[d="M9 21V9"]');
  animate(left, { translateX: [0, -2, 0.8, 0], scaleY: [1, 1.167, 0.933, 1] }, { duration: τmax });

  const fill = el.querySelector('path[stroke="none"]');
  const rest = `path("${fill.getAttribute("d")}")`;
  animate(fill, { d: [rest, tucked, wide, rest] }, { duration: τmax });
}
