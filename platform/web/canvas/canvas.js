// The browser adapter of package canvas. It carries out the steps of a drawing, and draws
// it once more when the canvas gets another size, the screen other pixels, or when a
// picture or a font has come. A step that a browser refuses is left out.
export default ({ find, fire, attach, hold, keep }) => {
	// What is known of each canvas: its context c, its size, its styles in own and whether
	// its width follows from its pixels, as the page and its code say it, the styles in put
	// that this adapter gave it, the room w and h that a drawing has in CSS pixels, how many
	// of the screen each of them has, its drawings and their pictures.
	const all = new Map();
	const size = ({ clientWidth, clientHeight }) => [clientWidth, clientHeight, devicePixelRatio, innerWidth].join();
	const sized = ({ width, height, maxWidth }) => ({ width, height, maxWidth });
	// What is there already stays as it is, also with its !important.
	const dress = ({ style }, styles) => {
		for (const x in styles) if (style[x] != styles[x]) style[x] = styles[x];
	};

	// hear takes over what the page's code has changed at a canvas itself.
	const hear = (s, list) => {
		const { canvas, own, put } = s;
		const { style } = canvas;
		const changed = list.filter(({ attributeName: name }) => {
			if (name == "style") return Object.keys(put).filter((x) => style[x] != put[x] && ((own[x] = style[x]), true)).length;
			if (name != "class") s[name] = canvas[name];
			return true;
		});
		if (!changed.length) return;
		dress(canvas, own);
		let said = canvas.computedStyleMap?.().get("width");
		if (!said) {
			// Older browsers only say that a width is "auto" as long as nobody sees the element.
			const { display } = style;
			style.setProperty("display", "none", "important");
			said = getComputedStyle(canvas).width;
			style.display = display;
		}
		s.auto = /auto|content/.test(said);
		return true;
	};

	// fit gives a canvas as many pixels as the screen has in its place. That must not change
	// the page's layout, although a canvas is as wide as it has pixels if no style says
	// something else. So this asks for the layout with the size that the page gave it, and
	// then looks for a style with which it stays the same.
	const fit = (s) => {
		const { canvas, width, height, auto, own } = s;
		dress(canvas, own);
		canvas.width = s.w = width;
		canvas.height = s.h = height;
		s.scale = 1;
		const { clientWidth, clientHeight } = canvas;
		// A canvas that nobody sees keeps its size.
		if (clientWidth && clientHeight) {
			const now = getComputedStyle(canvas);
			const { width: maxWidth, height: high } = now;
			const extra = (...list) => (now.boxSizing == "border-box" ? list.reduce((n, x) => n + parseFloat(now["padding" + x]) + parseFloat(now[`border${x}Width`]), 0) : 0);
			const more = extra("Left", "Right");
			const w = (s.w = parseFloat(maxWidth) - more);
			const h = (s.h = parseFloat(high) - extra("Top", "Bottom"));
			// Phones draw nothing at all with more than 2 ** 24 pixels. A canvas as large as the
			// screen always gets all of them.
			const most = Math.max(2 ** 24, screen.width * screen.height * devicePixelRatio ** 2);
			const best = Math.min(devicePixelRatio, Math.sqrt(most / w / h), 32767 / w, 32767 / h);
			const stays = (scale) => {
				s.scale = scale;
				canvas.width = Math.round(w * scale);
				canvas.height = Math.round(h * scale);
				return Math.abs(canvas.clientWidth - clientWidth) < 2 && Math.abs(canvas.clientHeight - clientHeight) < 2;
			};
			for (const styles of [auto && { width: width + more + "px" }, {}, { height: high }, { height: high, maxWidth }]) {
				if (!styles) continue;
				dress(canvas, { ...own, ...styles });
				// The second one keeps the shape of a high and narrow canvas.
				if (stays(best) || stays(Math.round(w * best) / w)) break;
			}
		}
		s.put = sized(canvas.style);
		s.last = size(canvas);
		// Safari only tells that a style goes away if somebody has read it as an attribute.
		canvas.getAttribute("style");
		s.changes.takeRecords();
	};

	const paint = (s) => {
		const { c, canvas, drawings } = s;
		c.clearRect(0, 0, canvas.width, canvas.height);
		//goweb:if canvas.add
		const { old, scale } = s;
		if (old) c.drawImage(old.x, 0, 0, old.w * scale, old.h * scale);
		//goweb:end
		drawings.forEach((e) => carry(s, e));
	};
	const anew = (s) => {
		fit(s);
		paint(s);
	};

	// css finds what stands for var(--name) and currentcolor in the page's styles.
	const css = (canvas, x) =>
		x.replace(/currentcolor|var\(\s*(--[^,)\s]+)\s*(,(?:[^()]|\([^()]*\))*)?\)/gi, (_, name = "color", other = "") => getComputedStyle(canvas).getPropertyValue(name).trim() || css(canvas, other.slice(1)));

	//goweb:if Drawing.DrawImage Drawing.DrawImagePart Drawing.FillPattern
	const picture = ({ pictures }, id) => {
		const x = pictures[id];
		if (x.complete === false || x.naturalWidth === 0) throw 0;
		return x;
	};
	//goweb:end

	// What needs something else than the browser's own function with the same name. made is
	// what the step before has returned, such as a gradient.
	const special = {
		//goweb:if Drawing.SetLineDash
		setLineDash: ({ c }, ...list) => c.setLineDash(list),
		//goweb:end
		//goweb:if Drawing.SetTransform
		setTransform({ c, scale }, ...matrix) {
			c.setTransform(scale, 0, 0, scale, 0, 0);
			c.transform(...matrix);
		},
		//goweb:end
		//goweb:if Gradient.AddColorStop
		addColorStop({ canvas, made }, color, at) {
			made.addColorStop(at, css(canvas, color));
			return made;
		},
		//goweb:end
		//goweb:if Drawing.FillPattern
		createPattern: (s, id) => s.c.createPattern(picture(s, id), "repeat"),
		//goweb:end
		//goweb:if Drawing.DrawImage Drawing.DrawImagePart
		drawImage(s, id, ...list) {
			const x = picture(s, id);
			const more = all.get(x)?.scale || 1;
			if (list.length == 4) {
				const [w, h] = [x.naturalWidth || x.videoWidth || x.width / more, x.naturalHeight || x.videoHeight || x.height / more];
				list[2] = list[2] || (list[3] ? (list[3] * w) / h : w);
				list[3] = list[3] || (list[2] * h) / w;
			} else for (let i = 4; i--; ) list[i] *= more;
			s.c.drawImage(x, ...list);
		},
		//goweb:end
		//goweb:if Drawing.Pixels
		putImageData({ c }, x, y, w, h, width, ...colors) {
			const x2 = document.createElement("canvas");
			x2.width = width;
			x2.height = colors.length / width;
			const data = new ImageData(x2.width, x2.height);
			const view = new DataView(data.data.buffer);
			colors.slice(0, x2.width * x2.height).forEach((color, i) => view.setUint32(i * 4, color * 256 + 255));
			x2.getContext("2d").putImageData(data, 0, 0);
			c.drawImage(x2, x, y, w, h);
		},
		//goweb:end
	};

	const carry = (s, e) => {
		const { canvas, c, scale } = s;
		const names = e.Name.split(" ");
		const texts = e.Text.split("\0");
		const steps = e.List.toJSON() || [];
		c.save();
		c.scale(scale, scale);
		c.beginPath();
		for (let i = 0, t = 0; i < steps.length; ) {
			const name = names[steps[i]];
			const count = steps[i + 1];
			const list = steps.slice(i + 2, (i += 2 + Math.max(count, ~count)));
			const text = count < 0 && texts[t++];
			if (count < 0) list.unshift(text);
			//goweb:if Drawing.DrawImage Drawing.DrawImagePart Drawing.FillPattern
			if (/^(drawImage|createPattern)$/.test(name)) s.pictures[text] = s.pictures[text] || find(text);
			//goweb:end
			//goweb:if Drawing.FillGradient Drawing.StrokeGradient Drawing.FillPattern
			if (name.startsWith("create")) s.made = 0;
			//goweb:end
			try {
				if (special[name]) s.made = special[name](s, ...list);
				else if (c[name].call) s.made = c[name](...list);
				//goweb:if Drawing.ShadowBlur Drawing.ShadowOffsetX Drawing.ShadowOffsetY
				// Browsers count these in pixels of the screen.
				else if (/^shadow[BO]/.test(name)) c[name] = list[0] * scale;
				//goweb:end
				else c[name] = count < 0 ? css(canvas, text) : count ? list[0] : s.made;
			} catch {}
		}
		for (let i = e.Num; i >= 0; i--) c.restore();
	};

	const sizes = new ResizeObserver((list) => {
		for (const { target } of list) {
			const s = all.get(target);
			if (!target.isConnected) {
				sizes.unobserve(target);
				all.delete(target);
			} else if (target.clientWidth && s.last != size(target)) {
				// A browser complains when a size changes once more before the next picture.
				requestAnimationFrame(() => anew(s));
			}
		}
	});
	const again = () => all.forEach((s) => s.canvas.clientWidth && s.last != size(s.canvas) && anew(s));
	attach(window, "resize", again);
	// No size changes when somebody moves the window to a screen with more pixels.
	const screens = {};
	const watch = () => {
		again();
		const ratio = devicePixelRatio;
		if (!screens[ratio]) attach((screens[ratio] = matchMedia(`(-webkit-device-pixel-ratio: ${ratio})`)), "change", watch);
	};
	watch();
	// In the evening, many websites get other colors by themselves.
	attach(matchMedia("(prefers-color-scheme: dark)"), "change", () => all.forEach(paint));
	//goweb:if Drawing.FillText Drawing.FillTextWithin Drawing.StrokeText
	// Safari doesn't tell when a font has come, but keeps the promise.
	const fonts = () => document.fonts.ready.then(() => all.forEach(paint));
	attach(document.fonts, "loading", fonts);
	fonts();
	//goweb:end
	//goweb:if Drawing.DrawImage Drawing.DrawImagePart Drawing.FillPattern
	attach(document, "load", ({ target }) => all.forEach((s) => Object.values(s.pictures).includes(target) && paint(s)), true);
	//goweb:end

	const open = (id) => {
		const canvas = find(id);
		let s = all.get(canvas);
		if (!s) {
			const c = canvas.getContext?.("2d");
			if (!c) throw Error(`the element ${id} is no <canvas>, or something else draws there`);
			const changes = new MutationObserver((list) => hear(s, list) && anew(s));
			s = { canvas, c, changes, width: canvas.width, height: canvas.height, own: sized(canvas.style), put: {}, drawings: [], pictures: {} };
			all.set(canvas, s);
			hear(s, [{ attributeName: "class" }]);
			fit(s);
			changes.observe(canvas, { attributeFilter: ["width", "height", "style", "class"] });
			sizes.observe(canvas);
			attach(canvas, "contextrestored", () => paint(s));
		} else if (hear(s, s.changes.takeRecords())) anew(s);
		return s;
	};
	return {
		//goweb:if canvas.file
		"canvas.file": (e) => {
			const wanted = hold(e.ID, () => {});
			const s = open(e.Name);
			const { canvas, c, w, h } = s;
			const type = "image/" + ({ jpg: "jpeg", jpeg: "jpeg", webp: "webp" }[e.Text.split(".").pop().toLowerCase()] || "png");
			const reply = (x) => wanted() && fire(e.ID, x);
			s.scale = e.Num ? e.Num / w : s.scale;
			canvas.width = Math.round(w * s.scale);
			canvas.height = Math.round(h * s.scale);
			paint(s);
			if (type == "image/jpeg") {
				c.globalCompositeOperation = "destination-over";
				c.fillStyle = "#fff";
				c.fillRect(0, 0, canvas.width, canvas.height);
			}
			try {
				canvas.toBlob((x) => {
					if (!x) return reply({ OK: false, Body: "the browser makes no picture of this size" });
					const name = x.type == type ? e.Text : e.Text.replace(/[^.]*$/, "png");
					reply({ Files: keep?.(new File([x], name, { type: x.type })) });
				}, type);
			} catch (x) {
				reply({ OK: false, Body: x.message });
			}
			anew(s);
		},
		//goweb:end
		//goweb:if canvas.measure
		"canvas.measure": (e) => {
			const wanted = hold(e.ID, () => {});
			const { c, canvas } = open(e.Name);
			const [name, text] = e.Text.split("\0");
			const font = css(canvas, name);
			const reply = () => {
				if (!wanted()) return;
				c.save();
				c.font = font;
				const { width } = c.measureText(text);
				c.restore();
				fire(e.ID, { Width: Math.ceil(width) });
			};
			document.fonts.load(font, text).then(reply, reply);
		},
		//goweb:end
		"canvas.draw": (e) => {
			const s = Object.assign(open(e.ID), { drawings: [e], pictures: {}, old: 0 });
			paint(s);
		},
		//goweb:if canvas.add
		"canvas.add": (e) => {
			const s = open(e.ID);
			const { canvas, w, h, drawings } = s;
			// When somebody draws by hand for a long time, the first lines become one picture. So
			// the page doesn't get slower and slower.
			if (drawings.length > 4999) {
				const x = document.createElement("canvas");
				x.width = canvas.width;
				x.height = canvas.height;
				x.getContext("2d").drawImage(canvas, 0, 0);
				s.old = { x, w, h };
				s.drawings = [];
			}
			s.drawings.push(e);
			carry(s, e);
		},
		//goweb:end
	};
};
