const TAU = Math.PI * 2;
const GRAIN = 1.5;
const TIERS = 3;
const COLD = 0.5 / TIERS;
const SPEED = 900;
const RIPPLE = 120;
const SETTLE = { lag: 0.24, span: 0.44, spark: 0.35, lead: 0.2, grain: 0.45 };
const motion = matchMedia("(prefers-reduced-motion: reduce)");
const dither = Float32Array.from({ length: 64 }, (_, k) => bayer(k & 7, k >> 3));
const ramp = (t) => (t <= 0 ? 0 : t >= 1 ? 1 : t * t * (3 - 2 * t));

function bayer(x, y) {
	let v = 0;
	for (let bit = 0; bit < 3; bit++) v = (v << 2) | ((((x ^ y) >> bit) & 1) << 1) | ((y >> bit) & 1);
	return (v + 0.5) / 64;
}

const grit = (i, j) => {
	const n = Math.sin(i * 127.1 + j * 311.7) * 43758.5453;
	return n - Math.floor(n);
};
const clock = () => (motion.matches ? Infinity : performance.now() / 1000);

function modules(svg) {
	const quiet = -svg.viewBox.baseVal.x;
	const dark = [...svg.querySelectorAll("rect")].map((cell) => [
		cell.x.baseVal.value,
		cell.y.baseVal.value,
		cell.closest("[data-auth-pair-finder]") ? 0 : 1,
	]);
	return { quiet, dark };
}

const FRINGE = 3;
const stipple = "#c5cefc";
const ground = "#222536";

export function exposure() {
	const grid = { core: 0, cell: 0, x: 0, y: 0, born: 0, until: 0, shown: false, still: null };
	let side = 0, lead = 0, lights = 0;
	let at, was, will, part, round, rects, flares;
	const on = getComputedStyle(document.documentElement).getPropertyValue("--ui-primary-400");

	const level = (i, k, now) => {
		const t = (now - at[k] - (i & 1 ? 0 : lead)) / SETTLE.span;
		return t <= 0 ? was[i] : t >= 1 ? will[i] : was[i] + (will[i] - was[i]) * t;
	};

	function prepare(svg) {
		const shown = svg && modules(svg);
		const core = svg ? svg.viewBox.baseVal.width : grid.core;
		const now = clock();
		if (core !== grid.core) {
			grid.core = core;
			side = core + FRINGE * 2;
			at = new Float64Array(side * side);
			was = new Float32Array(side * side * 2);
			will = new Uint8Array(side * side * 2);
			part = new Float32Array(side * side);
			round = new Uint8Array(side * side);
			rects = [0, 1].map(() => new Float32Array(side * side * 3));
			flares = new Float32Array(side * side * 4);
			for (let j = 0, k = 0; j < side; j++) {
				for (let i = 0; i < side; i++, k++) {
					const thin = 1 - (FRINGE - Math.min(i, j, side - 1 - i, side - 1 - j)) / (FRINGE + 1);
					part[k] = thin >= 1 ? 1 : thin > (grit(i + 7, j + 3) + dither[(j & 7) * 8 + (i & 7)]) / 2 ? (0.3 + 0.4 * thin) * (0.8 + 0.4 * grit(i + 11, j + 17)) : 0;
				}
			}
		} else {
			for (let k = 0; k < side * side; k++) {
				was[k * 2] = level(k * 2, k, now);
				was[k * 2 + 1] = level(k * 2 + 1, k, now);
			}
		}
		for (let k = 0; k < side * side; k++) {
			will[k * 2] = 0;
			will[k * 2 + 1] = shown && part[k] ? 1 : 0;
		}
		for (const [x, y, dot] of shown?.dark ?? []) {
			const k = (y + shown.quiet + FRINGE) * side + x + shown.quiet + FRINGE;
			will[k * 2] = 1;
			round[k] = dot;
		}
		lead = shown ? SETTLE.lead : 0;
		grid.shown = !!shown;

		grid.still = null;
		return grid.shown;
	}

	function start(eye) {
		const { shown } = grid;
		let longest = 0;
		grid.born = performance.now() / 1000;
		for (let j = 0, k = 0; j < side; j++) {
			for (let i = 0; i < side; i++, k++) {
				const away = shown ? Math.hypot(grid.x + (i - FRINGE + 0.5) * grid.cell - eye.x, grid.y + (j - FRINGE + 0.5) * grid.cell - eye.y) : 0;
				at[k] = grid.born + Math.max(0, away - RIPPLE / 2) / SPEED + dither[(j & 7) * 8 + (i & 7)] * SETTLE.lag * (shown ? 1 : 2);
				longest = Math.max(longest, away);
			}
		}
		grid.until = grid.born + longest / SPEED + SETTLE.lag * 2 + SETTLE.span + lead;

		if (motion.matches) grid.until = grid.born;
	}

	function print(ctx, scale) {
		if (!grid.cell || !side) return;
		const now = clock();
		if (motion.matches) grid.until = grid.born;
		if (now < grid.until) {
			lay(ctx, now);
			flash(ctx);
			return true;
		}
		if (!grid.shown) return false;
		grid.still ??= stamp(scale);
		if (!grid.still) return lay(ctx, Infinity);
		ctx.resetTransform();
		ctx.drawImage(grid.still, Math.round((grid.x - FRINGE * grid.cell) * scale), Math.round((grid.y - FRINGE * grid.cell) * scale));
		ctx.setTransform(scale, 0, 0, scale, 0, 0);
	}

	function lay(pen, now) {
		const { cell } = grid;
		const [sheets, squares] = rects;
		const x = grid.x - FRINGE * cell;
		const y = grid.y - FRINGE * cell;
		const dots = new Path2D();
		const motes = new Path2D();
		let sheeted = 0;
		let squared = 0;
		for (let j = 0, k = 0; j < side; j++) {
			for (let i = 0; i < side; i++, k++) {
				const weight = part[k];
				if (!weight) continue;
				const leaf = level(k * 2 + 1, k, now);
				const bed = level(k * 2, k, now);
				const cx = x + (i + 0.5) * cell;
				const cy = y + (j + 0.5) * cell;
				if (leaf > 0) {
					const swell = ramp((leaf - SETTLE.spark) / (1 - SETTLE.spark));
					const size = cell * weight * swell;
					if (weight < 1) {
						motes.moveTo(cx + size / 2, cy);
						motes.arc(cx, cy, size / 2, 0, TAU);
					} else if (size > 0) {
						sheets[sheeted++] = cx - size / 2;
						sheets[sheeted++] = cy - size / 2;
						sheets[sheeted++] = size;
					}
					if (leaf < 1) flare(cx, cy, Math.max(GRAIN, cell * weight * SETTLE.grain), leaf < SETTLE.spark ? leaf / SETTLE.spark : 1 - swell);
				}
				if (bed <= 0) continue;
				const size = cell * ramp(bed);
				if (round[k]) {
					dots.moveTo(cx + size / 2, cy);
					dots.arc(cx, cy, size / 2, 0, TAU);
				} else {
					squares[squared++] = cx - size / 2;
					squares[squared++] = cy - size / 2;
					squares[squared++] = size;
				}
			}
		}
		pen.fillStyle = stipple;
		for (let n = 0; n < sheeted; n += 3) pen.fillRect(sheets[n], sheets[n + 1], sheets[n + 2], sheets[n + 2]);
		pen.fill(motes);
		pen.fillStyle = ground;
		for (let n = 0; n < squared; n += 3) pen.fillRect(squares[n], squares[n + 1], squares[n + 2], squares[n + 2]);
		pen.fill(dots);
	}

	function stamp(scale) {
		const px = Math.round(side * grid.cell * scale);
		const sheet = new OffscreenCanvas(px, px);
		const pen = sheet.getContext("2d");
		if (!pen) return false;
		pen.setTransform(scale, 0, 0, scale, (FRINGE * grid.cell - grid.x) * scale, (FRINGE * grid.cell - grid.y) * scale);
		lay(pen, Infinity);
		return sheet;
	}

	function flare(x, y, size, power) {
		if (power < COLD) return;
		flares[lights++] = x - size / 2;
		flares[lights++] = y - size / 2;
		flares[lights++] = size;
		flares[lights++] = Math.min(TIERS, Math.round(power * TIERS));
	}

	function flash(ctx) {
		if (!lights) return;
		ctx.fillStyle = on;
		for (let tier = 1; tier <= TIERS; tier++) {
			ctx.globalAlpha = tier / TIERS;
			for (let i = 0; i < lights; i += 4) if (flares[i + 3] === tier) ctx.fillRect(flares[i], flares[i + 1], flares[i + 2], flares[i + 2]);
		}
		ctx.globalAlpha = 1;
		lights = 0;
	}

	function stop() {
		grid.shown = false;
		grid.until = 0;
		will.fill(0);
		at.fill(0);
		grid.still = null;
	}

	return { grid, prepare, start, print, stop };
}
