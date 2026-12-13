import { animate, τmax } from "../motion.js";

const dip = 'path("M 4.8 16.2 C 4.8 16.2 10.8 16.2 10.8 16.2 C 10.8 16.2 6.586 20.414 6.586 20.414 C 6.211 20.789 5.702 21 5.172 21 C 5.172 21 3.828 21 3.828 21 C 3.298 21 2.789 21.211 2.414 21.586 C 2.789 21.211 3 20.702 3 20.172 C 3 20.172 3 18.828 3 18.828 C 3 18.298 3.211 17.789 3.586 17.414 C 3.586 17.414 4.8 16.2 4.8 16.2 Z")';
const draw = 'path("M 7.2 13.8 C 7.2 13.8 13.2 13.8 13.2 13.8 C 13.2 13.8 6.586 20.414 6.586 20.414 C 6.211 20.789 5.702 21 5.172 21 C 5.172 21 3.828 21 3.828 21 C 3.298 21 2.789 21.211 2.414 21.586 C 2.789 21.211 3 20.702 3 20.172 C 3 20.172 3 18.828 3 18.828 C 3 18.298 3.211 17.789 3.586 17.414 C 3.586 17.414 7.2 13.8 7.2 13.8 Z")';

export default function (el) {
  const pipette = el.querySelector("g");
  animate(pipette, { translateX: [0, -1.5, 0.6, 0], translateY: [0, 1.5, -0.6, 0], rotate: [0, -6, 3, 0] }, { duration: τmax });

  const liquid = el.querySelector('path[stroke="none"]');
  const rest = `path("${liquid.getAttribute("d")}")`;
  animate(liquid, { d: [rest, dip, draw, rest] }, { duration: τmax });
}
