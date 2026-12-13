import { animate, stagger } from "../motion.js";

export default function (el) {
  const links = [
    el.querySelector('path[d^="m10.586"]'),
    el.querySelector('path[d="M6 12h12"]'),
    el.querySelector('path[d^="m18.586"]'),
  ];
  animate(links, { scale: [1, 1.06, 0.97, 1] }, { duration: 0.3, delay: stagger(0.09) });

  const stops = [
    el.querySelector('circle[cy="4"]'),
    el.querySelector('circle[cx="4"]'),
    el.querySelector('circle[cx="20"]'),
    el.querySelector('circle[cy="20"]'),
  ];
  animate(stops, { scale: [1, 1.32, 0.92, 1] }, { duration: 0.3, delay: stagger(0.09) });
}
