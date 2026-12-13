import { animate, τmax } from "../motion.js";

export default function (el) {
  const spark = el.querySelector("path");
  animate(spark, { scale: [1, 0.72, 1.18, 1], rotate: [0, 90] }, { duration: τmax });
}
