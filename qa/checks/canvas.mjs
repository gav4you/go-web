// Page code draws into canvases. The same is drawn here with the browser's own
// functions, and both pictures have to be the same.
import { is, ok, sleep, until } from "../lib.mjs";
import { compare } from "./parts.mjs";

/** A picture of 24 by 16 pixels in four colors, one of which lets light through. */
const photo = Buffer.from("iVBORw0KGgoAAAANSUhEUgAAABgAAAAQCAYAAAAMJL+VAAAANklEQVR42mJhmPn/PwMJ4P8sRlKUMzAx0BiMWjBqAeWA8f9dhgZSNKS/Z6gfjYNRC4aZBYABAN3QCIRJSwXRAAAAAElFTkSuQmCC", "base64");
/** A font in which each letter is a block, as wide as the font is large. */
export const block = Buffer.from("AAEAAAAKAIAAAwAgT1MvMkF8QGIAAAEoAAAAYGNtYXAAXwG+AAABkAAAAPJnbHlmygO1oAAAAowAAAAsaGVhZC4v8fIAAACsAAAANmhoZWEAtgBSAAAA5AAAACRobXR4AGQAAAAAAYgAAAAGbG9jYQAWAAsAAAKEAAAABm1heHAABAAGAAABCAAAACBuYW1lApMKiQAAArgAAAA2cG9zdAADAAAAAALwAAAAIAABAAAAAQAAKeawBV8PPPUAAwBkAAAAAOda2iMAAAAA51raIwAAAAAAZABQAAAAAwACAAAAAAAAAAEAAABQ/+wAAABkAAAAAABkAAEAAAAAAAAAAAAAAAAAAAABAAEAAAACAAQAAQAAAAAAAgAAAAAAAAAAAAAAAAAAAAAAAwBkAZAABQAEAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAABAAAAAAAAAAAAAAAAPz8/PwAAACAAfgBQ/+wAAABQABQAAAAAAAAAAAAAAAAAAAAgAAAAZAAAAAAAAAAAAAIAAAADAAAAFAADAAEAAAAUAAQA3gAAAAQABAABAAAAfv//AAAAIP//AAAAAQAEAAAAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAEAAQABAAAAAAALABYAAAABAAAAAAABAAEAAwAAMTUzFQEBAQAAAQAAAAAAZABQAAMAADE1MxVkUFAAAAAAAgAeAAMAAQQJAAEACgAAAAMAAQQJAAIADgAKAEIAbABvAGMAawBSAGUAZwB1AGwAYQByAAAAAwAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA==", "base64");

/** What package parts draws in the page Drawn. k says how many pixels of the screen
 * one in CSS has. */
const byHand = () => {
	const rounded = (c, x, y, w, h, r) => {
		c.moveTo(x + r, y);
		c.arcTo(x + w, y, x + w, y + h, r);
		c.arcTo(x + w, y + h, x, y + h, r);
		c.arcTo(x, y + h, x, y, r);
		c.arcTo(x, y, x + w, y, r);
		c.closePath();
	};
	globalThis.byHand = {
		shapes(c) {
			c.fillRect(5, 5, 60, 40);
			c.clearRect(15, 15, 30, 10);
			c.strokeRect(75.5, 5.5, 40, 30);
			c.stroke(new Path2D("M130 5 L170 45 L130 45 Z"));
			c.beginPath();
			c.moveTo(180, 5);
			c.quadraticCurveTo(230, 5, 230, 45);
			c.bezierCurveTo(210, 25, 200, 65, 180, 45);
			c.fill();
			c.beginPath();
			c.rect(5, 60, 40, 30);
			rounded(c, 55, 60, 60, 30, 10);
			// This one goes upwards, and its corners take all of the height.
			c.moveTo(140, 90);
			c.arcTo(165, 90, 165, 60, 15);
			c.arcTo(165, 60, 125, 60, 15);
			c.arcTo(125, 60, 125, 90, 15);
			c.arcTo(125, 90, 165, 90, 15);
			c.closePath();
			c.stroke();
			c.beginPath();
			c.arc(200, 80, 20, 0, 1.5 * Math.PI);
			c.lineTo(200, 80);
			c.fill();
			c.beginPath();
			c.arc(250, 80, 20, 0, 1.5 * Math.PI, true);
			c.lineTo(250, 80);
			c.fill();
			c.beginPath();
			c.moveTo(5, 110);
			c.arcTo(65, 110, 65, 150, 20);
			c.lineTo(65, 150);
			c.stroke();
			c.beginPath();
			c.ellipse(110, 130, 40, 15, Math.PI / 8, 0, 1.5 * Math.PI);
			c.stroke();
			c.beginPath();
			c.ellipse(200, 130, 40, 15, -Math.PI / 8, 0, 1.5 * Math.PI, true);
			c.stroke();
			c.beginPath();
			c.arc(30, 180, 18, 0, 2 * Math.PI);
			c.arc(50, 180, 18, 0, 2 * Math.PI);
			c.fill("evenodd");
			c.save();
			c.beginPath();
			c.arc(110, 180, 18, 0, 2 * Math.PI);
			c.clip();
			c.fillRect(90, 160, 20, 40);
			c.restore();
			c.save();
			c.beginPath();
			c.rect(140, 160, 60, 40);
			c.rect(150, 170, 40, 20);
			c.clip("evenodd");
			c.fillRect(130, 165, 60, 40);
			c.restore();
			c.stroke(new Path2D("M220 165 L280 195"));
		},
		styles(c, k) {
			["#09f", "rgba(102, 204, 0, 0.5)", "rgb(200, 0, 100)", "#0a7", "#0a7"].forEach((color, i) => {
				c.fillStyle = color;
				c.fillRect(5 + i * 25, 5, 20, 30);
			});
			c.strokeStyle = "#0a7";
			c.lineWidth = 5;
			c.strokeRect(135, 8, 30, 24);
			c.fillStyle = "rgba(0, 170, 119, 0.5)";
			c.fillRect(175, 5, 30, 20);
			c.clearRect(184, 12, 12, 28);
			c.strokeStyle = "black";
			c.lineWidth = 9;
			["butt", "round", "square"].forEach((cap, i) => {
				c.lineCap = cap;
				c.stroke(new Path2D(`M${15 + i * 20} 55 v30`));
			});
			c.lineCap = "butt";
			["miter", "round", "bevel", "bevel"].forEach((join, i) => {
				c.lineJoin = join;
				c.stroke(new Path2D(`M${80 + i * 50} 80 l15 -20 l15 20`));
			});
			c.lineWidth = 3;
			c.setLineDash([12, 4]);
			c.lineDashOffset = 6;
			c.strokeRect(10, 105, 80, 30);
			c.setLineDash([]);
			c.strokeRect(20, 115, 60, 10);
			c.save();
			Object.assign(c, { shadowColor: "rgba(0, 0, 0, 0.6)", shadowBlur: 4 * k, shadowOffsetX: 6 * k, shadowOffsetY: 3 * k, fillStyle: "#fd0" });
			c.fillRect(110, 105, 40, 25);
			c.restore();
			const line = c.createLinearGradient(170, 0, 230, 0);
			[["#09f", 0], ["#0a7", 0.5], ["transparent", 1]].forEach(([color, at]) => line.addColorStop(at, color));
			c.fillStyle = line;
			c.fillRect(170, 105, 60, 30);
			const ring = c.createRadialGradient(265, 120, 5, 265, 120, 25);
			ring.addColorStop(0, "red");
			ring.addColorStop(1, "blue");
			c.strokeStyle = ring;
			c.lineWidth = 10;
			c.strokeRect(250, 105, 30, 30);
			// On a Mac, the edges of a gradient are others than those of a color.
			const same = c.createLinearGradient(0, 0, 0, 20);
			[0, 1].forEach((at) => same.addColorStop(at, "#0a7"));
			c.fillStyle = same;
			c.fillRect(220, 5, 20, 20);
			c.fillRect(250, 5, 20, 20);
		},
		words(c) {
			c.fillText("small", 5, 15);
			c.font = "24px serif";
			c.fillText("Straße 日本", 5, 45);
			c.strokeText("Outline", 150, 45);
			c.font = "bold 24px sans-serif";
			c.fillText("rem", 5, 80);
			c.font = "bold 20px sans-serif";
			c.fillText("var", 80, 80);
			c.fillText("before", 150, 80);
			c.font = "12px sans-serif";
			["start", "end", "left", "right", "center"].forEach((align, i) => {
				c.textAlign = align;
				c.fillText(align, 150, 100 + i * 14);
			});
			c.textAlign = "left";
			["top", "hanging", "middle", "alphabetic", "ideographic", "bottom"].forEach((line, i) => {
				c.textBaseline = line;
				c.fillText(line, 5 + i * 48, 180);
			});
			c.fillText("much too long for this", 5, 120, 60);
			c.textBaseline = "alphabetic";
			c.font = "20px Block";
			c.fillText("xx", 240, 80);
		},
		places(c) {
			c.fillStyle = "#f30";
			c.save();
			c.translate(40, 30);
			c.rotate(Math.PI / 6);
			c.scale(2, 0.5);
			c.fillRect(-10, -10, 20, 20);
			c.transform(1, 0.2, -0.2, 1, 40, 0);
			c.fillRect(0, 0, 20, 20);
			c.restore();
			c.fill(new Path2D("M150 10 h30 l15 30 h-30 z"));
			c.fillRect(220, 10, 30, 30);
			c.fillStyle = "#09f";
			c.fillRect(260, 10, 30, 30);
		},
		pictures(c, k) {
			const draw = (...list) => c.drawImage(document.getElementById("photo"), ...list);
			draw(5, 5, 24, 16);
			draw(35, 5, 48, 32);
			draw(95, 5, 48, 32);
			draw(155, 5, 20, 40);
			draw(6, 4, 12, 8, 185, 5, 60, 40);
			c.imageSmoothingEnabled = false;
			draw(5, 60, 72, 48);
			c.imageSmoothingEnabled = true;
			const shapes = document.getElementById("shapes");
			c.drawImage(shapes, 90, 60, 90, 60);
			c.drawImage(shapes, 175 * k, 55 * k, 100 * k, 50 * k, 190, 60, 100, 50);
			c.fillStyle = c.createPattern(document.getElementById("photo"), "repeat");
			c.fillRect(5, 125, 80, 40);
			// The last row of the list isn't complete, and is left out.
			["f00", "0f0", "00f", "000", "fff", "808080", "123456", "fedcba", "ff8000", "0080ff", "8000ff", "00ff80"].forEach((color, i) => {
				c.fillStyle = "#" + color;
				c.fillRect(100 + (i % 4) * 12, 128 + Math.floor(i / 4) * 12, 12, 12);
			});
		},
		first(c) {
			c.fillRect(0, 0, 8, 20);
			c.fillStyle = "#f30";
			c.fillRect(20, 0, 8, 20);
		},
		second(c) {
			c.fillRect(0, 0, 8, 20);
			c.fillStyle = "#f30";
			c.fillRect(40, 0, 8, 20);
		},
		third(c) {
			c.fillRect(0, 0, 8, 12);
			c.fillStyle = "#f30";
			c.fillRect(0, 12, 8, 8);
		},
	};
};

/** Draws each picture by hand, and says which ones are others. */
const differ = (page) =>
	page.evaluate(() => {
		const k = devicePixelRatio;
		// A browser may keep a canvas elsewhere, and draw it a little differently into
		// others, as soon as a script has read it. So all are drawn before that.
		const pairs = Object.entries(byHand).map(([id, draw]) => {
			const ours = document.getElementById(id);
			const x = document.createElement("canvas");
			[x.width, x.height] = [ours.clientWidth * k, ours.clientHeight * k].map(Math.round);
			const c = x.getContext("2d");
			c.scale(k, k);
			draw(c, k);
			return [id, ours, x];
		});
		return pairs
			.map(([id, ours, x]) => {
				if (ours.width != x.width || ours.height != x.height) return `${id} has ${ours.width} by ${ours.height} pixels, and not ${x.width} by ${x.height}`;
				const [a, b] = [ours, x].map((x) => x.getContext("2d").getImageData(0, 0, x.width, x.height).data);
				if (!b.some(Boolean)) return id + " is empty by hand, too";
				// On edges, a graphics card may count a little differently.
				const wrong = Array.from(b.keys()).filter((i) => Math.abs(b[i] - a[i]) > 48);
				const [across, down] = [(i) => ((i >> 2) % x.width) / k, (i) => Math.floor((i >> 2) / x.width) / k].map((f) => wrong.map(f));
				// Where a pixel of the page is 2.6 pixels of the screen, many edges lie between two.
				return wrong.length > (k % 1 ? b.length / 500 : 0) ? `${id}: ${wrong.length} numbers from ${Math.min(...across)}, ${Math.min(...down)} to ${Math.max(...across)}, ${Math.max(...down)}` : "";
			})
			.filter(Boolean);
	});

/** The color of a canvas at some places, which count in CSS pixels. */
const colors = (page, id, ...places) =>
	page.evaluate(
		([id, places]) => {
			const x = document.getElementById(id);
			const k = x.width / parseFloat(getComputedStyle(x).width);
			return places.map(([left, top]) => [...x.getContext("2d").getImageData(left * k, top * k, 1, 1).data].join());
		},
		[id, places],
	);
const [blue, orange, black, nothing] = ["0,153,255,255", "255,51,0,255", "0,0,0,255", "0,0,0,0"];

const files = (site) => {
	for (const name of ["Drawn", "Board", "Filed", "Misdrawn"]) Object.assign(site.extra, { [`/parts/${name}/photo.png`]: photo, [`/parts/${name}/late.png`]: photo, [`/parts/${name}/block.ttf`]: block });
};
const shown = (page) => until(page, "the picture coming", () => document.getElementById("photo").naturalWidth > 0);
const conditions = () => {
	const real = matchMedia;
	globalThis.asked = {};
	globalThis.sizesSeen = [];
	const RO = ResizeObserver;
	globalThis.ResizeObserver = class extends RO {
		constructor(f) {
			super((list, o) => {
				sizesSeen.push([Math.round(performance.now()), ...list.map((x) => [x.target.id, x.contentRect.width, x.contentRect.height])]);
				f(list, o);
			});
		}
	};
	globalThis.mistakes = [];
	addEventListener("error", (e) => mistakes.push(e.message));
	globalThis.matchMedia = (condition) => (asked[condition] = real.call(globalThis, condition));
};
const drawn = {
	serve(site) {
		files(site);
		site.fault = ({ path }) => (/block/.test(path) ? { wait: 700 } : undefined);
	},
	scripts: [byHand, conditions],
	act: shown,
	shows: "drawn",
	async check(page) {
		await until(page, "the font coming", () => document.fonts.check("20px Block"));
		await sleep(100);
		is(await differ(page), [], "pictures that are others than by hand");
		is(await colors(page, "styles", [90, 20]), ["0,170,119,255"], "the page's color");
		await page.evaluate(() => {
			document.documentElement.style.setProperty("--accent", "#f0f");
			asked["(prefers-color-scheme: dark)"].dispatchEvent(new Event("change"));
		});
		is(await colors(page, "styles", [90, 20]), ["255,0,255,255"], "the page's color in the evening");
	},
};

// Beside each canvas stands the same one once more, in which nobody draws.
const fitted = {
	async act(page) {
		const wrong = () =>
			page.evaluate(() =>
				[...document.querySelectorAll("canvas[id^=fit]")]
					.map((x) => {
						const [a, b] = [x, document.getElementById(x.id.replace("fit", "same"))].map((x) => x.getBoundingClientRect());
						const size = [a, b].map((r) => `${r.width.toFixed(1)} by ${r.height.toFixed(1)}`);
						if (Math.abs(a.width - b.width) > 2 || Math.abs(a.height - b.height) > 2) return `${x.id} is ${size[0]}, and ${size[1]} without a drawing`;
						if (!x.clientWidth) return "";
						const s = getComputedStyle(x);
						const [w, h] = [
							["width", "paddingLeft", "paddingRight", "borderLeftWidth", "borderRightWidth"],
							["height", "paddingTop", "paddingBottom", "borderTopWidth", "borderBottomWidth"],
						].map(([all, ...rest]) => (parseFloat(s[all]) - (s.boxSizing == "border-box" ? rest.reduce((n, x) => n + parseFloat(s[x]), 0) : 0)) * devicePixelRatio);
						// In a high and narrow one, half a pixel more in its width makes much of its height.
						if (Math.abs(x.width - w) > 2 || Math.abs(x.height - h) > Math.max(2, h / w)) return `${x.id} has ${x.width} by ${x.height} pixels, and not ${w} by ${h}`;
						const color = x.getContext("2d").getImageData(x.width - 2, x.height - 2, 1, 1).data.join();
						return color == "0,153,255,255" ? "" : `${x.id} isn't drawn: ${color}`;
					})
					.filter(Boolean),
			);
		const right = async (when) => {
			let list;
			for (let i = 0; i < 40 && (list = await wrong()).length; i++) await sleep(50);
			is(list, [], "canvases with a wrong size " + when);
		};
		await right("at the start");
		await page.evaluate(() => document.querySelectorAll(".later").forEach((x) => (x.localName == "details" ? (x.open = true) : (x.hidden = false))));
		await right("after all can be seen");
		for (const width of [700, 431.7, 250, 640, 900]) {
			await page.evaluate((width) => (document.getElementById("wall").style.width = width + "px"), width);
			await right(`in a room of ${width}`);
		}
	},
};

const board = {
	serve(site) {
		files(site);
		site.fault = ({ path }) => (/late|block/.test(path) ? { wait: /late/.test(path) ? 500 : 1000 } : undefined);
	},
	scripts: [conditions],
	act: async (page) => {
		const ratio = await page.evaluate(() => devicePixelRatio);
		const fills = async (w, h) => {
			const size = `${w}x${h}`;
			await until(page, "the page drawing for " + size, (size) => document.getElementById("out").textContent == size, size);
			const [width, height] = await page.evaluate(() => [document.getElementById("board").width, document.getElementById("board").height]);
			const k = await page.evaluate(() => devicePixelRatio);
			// An action gets the size without the part behind the comma.
			ok(Math.abs(width - w * k) <= k && Math.abs(height - h * k) <= k, `${width} by ${height} pixels for ${size} with ${k} of the screen for each`);
			is(await colors(page, "board", [5, 5], [w - 5, h - 5], [w / 2, h / 2]), [orange, orange, blue], "the corners and the middle for " + size);
		};
		const wide = (px) => page.evaluate((px) => void (document.getElementById("wall").style.width = px + "px"), px);
		await fills(300, 150);
		for (const px of [400, 402, 700]) {
			await wide(px);
			await fills(Math.round(px / 2), Math.round(px / 4));
		}
		// The pen starts at 20, 20 of the drawing, inside of the border and the padding. A line
		// upwards has another color.
		const pen = (type, x, y) =>
			page.evaluate(
				([type, x, y]) => {
					const board = document.getElementById("board");
					const { left, top } = board.getBoundingClientRect();
					board.dispatchEvent(new PointerEvent(type, { clientX: left + 10 + x, clientY: top + 8 + y, buttons: 1, bubbles: true, cancelable: true }));
				},
				[type, x, y],
			);
		await pen("pointerdown", 20, 20);
		await pen("pointermove", 100, 60);
		await pen("pointermove", 180, 20);
		// This one lets light through, and nothing is behind it. So it would be darker if it were
		// there twice.
		await pen("pointerdown", 230, 150);
		await pen("pointermove", 230, 170);
		const line = () => colors(page, "board", [60, 40], [100, 60], [140, 40], [60, 30], [5, 5], [230, 155]);
		const kept = [black, orange, orange, blue, orange, "0,0,0,153"];
		const diag = () => page.evaluate(() => JSON.stringify([globalThis.sizesSeen, gowebSteps.map(([name, list], i) => name + (name == "room" ? JSON.stringify(list).slice(0, 300) : ""))]));
		const first = await line();
		if (first + "" != kept + "") throw Error("DIAG1 " + first + " " + (await diag()));

		// The browser's zoom changes how many pixels one of CSS has.
		const zoom = (k) =>
			page.evaluate((k) => {
				Object.defineProperty(globalThis, "devicePixelRatio", { value: k, configurable: true });
				dispatchEvent(new Event("resize"));
			}, k);
		await zoom(3);
		is(await page.evaluate(() => document.getElementById("board").width), 1050, "pixels in a row with three for each");
		const second = await line();
		if (second + "" != kept + "") throw Error("DIAG2 " + second + " " + (await diag()));
		await zoom(ratio);
		// When somebody moves the window to another screen, no size changes.
		for (const k of [ratio + 2, ratio, ratio + 2, ratio]) {
			await page.evaluate((k) => {
				const query = asked[`(-webkit-device-pixel-ratio: ${devicePixelRatio})`];
				Object.defineProperty(globalThis, "devicePixelRatio", { value: k, configurable: true });
				query.dispatchEvent(new Event("change"));
			}, k);
			is(await page.evaluate(() => document.getElementById("board").width), 350 * k, `pixels in a row on a screen with ${k} for each`);
			is(await line(), kept, `the line on a screen with ${k} pixels for each`);
		}
		// Nothing is drawn again when the canvas stays as it is.
		await page.evaluate(() => {
			document.getElementById("board").getContext("2d").clearRect(0, 0, 9999, 9999);
			dispatchEvent(new Event("resize"));
		});
		is((await line())[0], nothing, "the canvas after a change of the window that isn't its own");
		await zoom(3);
		await zoom(ratio);
		is(await line(), kept, "the line after the next change");
		if (ratio == 1) {
			// The first of very many lines become one picture.
			await page.evaluate(() => {
				const board = document.getElementById("board");
				const { left, top } = board.getBoundingClientRect();
				for (let i = 0; i < 5200; i++) board.dispatchEvent(new PointerEvent("pointermove", { clientX: left + 190 - (i % 2), clientY: top + 28 + Math.min(i, 140), buttons: 1, bubbles: true }));
			});
			const both = async () => [...(await line()), ...(await colors(page, "board", [180, 110], [180, 155], [150, 155]))];
			is(await both(), [...kept, black, black, nothing], "what somebody has drawn for a long time");
			await zoom(2);
			is(await both(), [...kept, black, black, nothing], "what somebody has drawn for a long time, with two pixels for each");
			await zoom(1);
			await wide(640);
			await fills(320, 160);
			await wide(700);
			await fills(350, 175);
			is(await both(), [blue, blue, blue, blue, orange, nothing, blue, nothing, nothing], "the next drawing after it");
		}

		await page.click("#button");
		await until(page, "the canvas getting another height", (k) => document.getElementById("plain").height == Math.round(160 * k), ratio);
		is(await colors(page, "plain", [25, 150], [75, 150]), [black, nothing], "what is drawn for the new height");

		// Other scripts, and page code that draws nothing after it, can change it, too.
		const changed = async (what, change, width, height) => {
			await page.evaluate(change);
			await until(page, "the canvas getting the size of " + what, (size) => ["width", "height"].every((x, i) => document.getElementById("plain")[x] == Math.round(size[i])), [width * ratio, height * ratio]);
			is(await colors(page, "plain", [25, height - 10], [width - 10, height - 10]), [black, width > 60 ? nothing : black], "the drawing with " + what);
		};
		await changed("a style", () => void (document.getElementById("plain").style.width = "100px"), 100, 80);
		await changed("no style", () => void (document.getElementById("plain").style.width = ""), 200, 160);
		await changed("a class", () => void (document.getElementById("plain").className = "small"), 50, 40);
		await changed("no class", () => void (document.getElementById("plain").className = ""), 200, 160);
		await changed("a style that is important", () => void document.getElementById("plain").style.setProperty("width", "100px", "important"), 100, 80);
		await changed("another class", () => void (document.getElementById("plain").className = "small"), 100, 80);
		is(await page.evaluate(() => document.getElementById("plain").style.getPropertyPriority("width")), "important", "the canvas's own style");
		await changed("none of them", () => ["style", "class"].forEach((name) => document.getElementById("plain").removeAttribute(name)), 200, 160);

		// Phones draw nothing when a canvas has more than 2 ** 24 pixels, and no browser has
		// more than 32767 in a row.
		for (const [w, h] of [
			[6000, 6000],
			[40000, 100],
		]) {
			await page.evaluate((size) => ["width", "height"].forEach((x, i) => (document.getElementById("plain").style[x] = size[i] + "px")), [w, h]);
			await until(page, "a very large canvas", (w) => document.getElementById("plain").width > 4000 && document.getElementById("plain").clientWidth == w, w);
			const [width, height] = await page.evaluate(() => [document.getElementById("plain").width, document.getElementById("plain").height]);
			ok(width * height <= 2 ** 24 && width < 32768 && (width * height > 2 ** 24 * 0.99 || width == 32767), `${width} by ${height} pixels for ${w} by ${h}`);
			is(await colors(page, "plain", [25, 50], [75, 50]), [black, nothing], `the drawing in ${w} by ${h}`);
		}
		await changed("no size of its own", () => document.getElementById("plain").removeAttribute("style"), 200, 160);

		// A browser can lose what a canvas shows, for example when the computer has slept.
		await page.evaluate(() => {
			const x = document.getElementById("plain");
			x.getContext("2d").clearRect(0, 0, x.width, x.height);
			x.dispatchEvent(new Event("contextrestored"));
		});
		is(await colors(page, "plain", [25, 150], [75, 150]), [black, nothing], "the drawing that the browser had lost");
		is(await page.evaluate(() => document.getElementById("plain").style.length < 2), true, "the canvas has one style at most");

		await page.evaluate(() => document.getElementById("third").click());
		is(await colors(page, "plain", [6, 4], [75, 10], [25, 150]), [nothing, nothing, nothing], "the drawing before the picture and the font have come");
		await until(page, "the picture coming", () => document.getElementById("late").naturalWidth > 0);
		is(await colors(page, "plain", [6, 4]), [blue], "the late picture");
		await until(page, "the font coming", () => document.fonts.check("20px Block"));
		await sleep(100);
		is(await colors(page, "plain", [45, 10], [75, 10], [85, 10], [6, 4]), [black, black, nothing, blue], "two letters of the late font");

		// Another script puts another picture in its place.
		await page.evaluate(() => {
			const x = Object.assign(document.createElement("canvas"), { id: "late", width: 24, height: 16 });
			const c = x.getContext("2d");
			c.fillStyle = "#f30";
			c.fillRect(0, 0, 24, 16);
			document.getElementById("late").replaceWith(x);
			document.getElementById("third").click();
		});
		is(await colors(page, "plain", [6, 4], [45, 10]), [orange, black], "a picture that has taken the place of another one");

		// What page code draws while nobody can see it gets its pixels later.
		const hide = (hidden) => page.evaluate((hidden) => ["wall", "list"].forEach((id) => (document.getElementById(id).hidden = hidden)), hidden);
		await hide(true);
		await page.click("#press");
		await until(page, "another canvas coming", () => document.getElementById("plain").parentNode.id == "list");
		await hide(false);
		await until(page, "the other canvas getting its pixels", (k) => document.getElementById("plain").width == 300 * k, ratio);
		is(await colors(page, "plain", [295, 145]), [black], "the canvas that page code has made");
		await fills(350, 175);
		is(await page.evaluate(() => document.getElementById("board").parentNode.innerHTML.replace(/ style="[^"]*"/, "")), '<canvas id="board" width="350" height="175">what it shows</canvas>'.replace(/350|175/g, (n) => String(Math.round(n * ratio))), "the canvas");
		is(await page.evaluate(() => mistakes), [], "what the browser complains about");
	},
	shows: "350x175",
};

export default [
	{
		id: "canvas",
		area: "Correctness",
		name: "Page code draws the same as a script by hand with each function of a canvas, sharp on each screen and in each place, on top of what is there, and with pictures and fonts that come late, and makes files of it",
		run: (t) =>
			compare(t, {
				Drawn: drawn,
				"Drawn on a screen with twice as many pixels": { ...drawn, profile: { deviceScaleFactor: 2 } },
				"Drawn on a screen with a quarter more pixels": { ...drawn, profile: { deviceScaleFactor: 1.25 } },
				Fitted: fitted,
				"Fitted on a screen with twice as many pixels": { ...fitted, profile: { deviceScaleFactor: 2 } },
				"Fitted on a screen with a quarter more pixels": { ...fitted, profile: { deviceScaleFactor: 1.25 } },
				Board: board,
				"Board on a screen with twice as many pixels": { ...board, profile: { deviceScaleFactor: 2 } },
				Filed: {
					serve: files,
					act: async (page, open, site) => {
						await until(page, "the page sending a file", () => /sent/.test(document.getElementById("out").textContent));
						const look = (id) =>
							page.evaluate(async (id) => {
								const link = document.getElementById(id);
								const file = await (await fetch(link.href)).blob();
								const picture = new Image();
								picture.src = link.href;
								await picture.decode();
								const x = document.createElement("canvas");
								[x.width, x.height] = [picture.naturalWidth, picture.naturalHeight];
								const c = x.getContext("2d");
								c.drawImage(picture, 0, 0);
								const at = (x0, y0) => [...c.getImageData((x0 * x.width) / 200, (y0 * x.height) / 80, 1, 1).data].map((n) => Math.round(n / 8) * 8).join();
								return [link.download, file.type, x.width, x.height, at(60, 40), at(5, 5)];
							}, id);
						const k = await page.evaluate(() => devicePixelRatio);
						is(await look("link"), ["chart.png", "image/png", 200 * k, 80 * k, "0,152,256,256", "0,0,0,0"], "the file with a chart");
						const large = await look("there");
						// A JPEG only comes close to a color.
						ok(/^(0|8),(144|152|160),(248|256),256$/.test(large[4]), "the color in the JPEG: " + large[4]);
						is(large.filter((_, i) => i != 4), ["large.jpg", "image/jpeg", 1500, 600, "256,256,256,256"], "the large file");
						// Not all browsers can write a WebP.
						ok(["small.webp image/webp", "small.png image/png"].includes(await page.evaluate(() => document.getElementById("out").title)), "the name of the small file");
						is(await page.evaluate(() => [document.getElementById("plain").width, document.getElementById("plain").height]), [200 * k, 80 * k], "the size of the canvas after that");
						is(await colors(page, "plain", [60, 40], [5, 5]), [blue, nothing], "what the canvas shows after that");
						// A browser makes no file of what another website has given.
						await page.evaluate((url) => (document.getElementById("photo").src = url), site.url.replace("127.0.0.1", "localhost") + "parts/Filed/photo.png");
						await until(page, "the picture of another website coming", () => /localhost/.test(document.getElementById("photo").currentSrc) && document.getElementById("photo").complete);
						await page.click("#button");
						await until(page, "one more file", () => document.getElementById("link").download == "higher.png");
						is(await look("link"), ["higher.png", "image/png", 200 * k, 100 * k, "0,152,256,256", "0,0,0,0"], "the file of a canvas that has just got another height");
					},
					shows: "wide 80|sent reply.json  ok 200 hello|made no",
				},
				Moving: {
					// In Chrome, the first two pictures of a page can have the same time.
					scripts: [
						() => {
							const real = requestAnimationFrame;
							let first;
							let count = 0;
							globalThis.requestAnimationFrame = (f) => real((ms) => f(count++ ? (count < 3 ? first : ms) : (first = ms)));
						},
					],
					shows: "tick at the start|tick later|tick later",
					check: async (page) => {
						await sleep(200);
						is(await page.evaluate(() => document.getElementById("out").textContent), "tick at the start|tick later|tick later", "pictures after the last one");
					},
				},
			}),
	},
	{
		id: "misdrawn",
		area: "Correctness",
		name: "On the computer of whoever makes a page, the console names the steps of a drawing that a browser leaves out without a word",
		async run(t) {
			const site = await t.site("conform", { base: "/" });
			files(site);
			const page = await (await t.profile({ record: true })).newPage();
			await page.goto(site.url + "parts/Misdrawn/");
			await until(page, "the hints", () => performance.getEntriesByType("resource").some(({ name }) => name.includes("hints")));
			await shown(page);
			const before = "keeps the one before";
			const size = 'The size needs a unit and stands before the name, such as "16px sans-serif"';
			const degrees = "angles count in radians. A whole circle is 2*math.Pi, and 90 degrees are math.Pi/2";
			const drew = '. The action press drew this in the canvas "plain"';
			const asked = ". The action press asked for this";
			const wanted = [
				[], // a drawing without a mistake
				[`FillStyle("blu"): the browser doesn't know this color, and ${before}`],
				[`StrokeStyle("var(--nothing)"): the styles of this page have no value for --nothing, so the browser ${before}`],
				[`Font("20 px Arial"): the browser doesn't know this font, and ${before}. ${size}`],
				["FillRect(5, 5, +Inf, 10): browsers leave out a step with a number that is infinite or none. Perhaps something was divided by 0"],
				["Arc(50, 50, -5, 0, 1): "], // and what the browser says
				[`LineWidth(0): the browser doesn't take this number, and ${before}`],
				['AddColorStop("grren", 0): the browser doesn\'t know this color, and leaves it out'],
				[`TextAlign("middle"): the browser doesn't know this word, and ${before}`],
				["SetLineDash(5, -5): a dash can't be shorter than 0, so the browser keeps those before"],
				['DrawImage("late", 0, 0, 0, 0): the picture of this element isn\'t there. It needs an address in src, and an SVG a width and a height'],
				["a path ends without Stroke or Fill, so nobody sees it"],
				["Stroke also draws what stands in this path since the last BeginPath once more, in the new color or width. Call BeginPath before the next line or shape"],
				[`Arc(50, 50, 20, 0, 90): ${degrees}`, `Rotate(45): ${degrees}`],
				['Draw shows 2 drawings one after the other in the canvas "plain", and each one takes away the one before. One Drawing can have all of it, and Add draws on top'],
				[`MeasureText("wide", "plain", "bold"): the browser doesn't know this font. ${size}`],
				['DrawImage("late", 0, 0, 0, 0): browsers don\'t load a picture that nobody sees as long as it has loading="lazy"'],
			];
			for (const [i, want] of wanted.entries()) {
				await page.click("#button");
				await until(page, "the drawing " + (i + 1), (n) => gowebSteps.filter(([name]) => name == "press").length == n, i + 1);
				if (want.length) await until(page, "a hint about the drawing " + (i + 1), () => qa.problems.length > 0);
				else await sleep(200);
				const got = await page.evaluate(() => qa.problems.splice(0));
				const end = /^(Draw |Measure)/.test(want[0]) ? asked : drew;
				if (i == 5) ok(got.length == 1 && got[0].startsWith("goweb: " + want[0]) && got[0].endsWith(end) && got[0].length > 80, "the hint about a wrong radius: " + got);
				else is(got, want.map((x) => "goweb: " + x + end), "hints about the drawing " + (i + 1));
			}
			// What can't be at all stops the page.
			for (const [button, want] of [
				["#button", "the element out is no <canvas>, or something else draws there. The action press asked for this"],
				["#press", "the page has no element nobody. The action gone asked for this"],
			]) {
				await page.goto(site.url + "parts/Strange/");
				await until(page, "the page opening", () => globalThis.gowebSteps?.length);
				await page.click(button);
				await until(page, "the message of a page that has stopped", () => !document.getElementById("goweb-stopped").hidden && qa.problems.length);
				const got = await page.evaluate(() => qa.problems.splice(0));
				ok(got.some((x) => x.includes(want)), "what the console says: " + got);
			}
		},
	},
];
