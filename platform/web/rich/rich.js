// The browser adapter of package rich. It lets people write into an element, and turns
// what a browser made of it into the text that package rich has.
export default ({ find, fire, text, attach }) => {
	// This part is text.go once more, and a test compares the two. A block is its kind and
	// its runs, and a run is its text, its looks as a sum and its link.
	const looks = ["strong", "em", "u", "s"];
	const signs = { amp: "&", lt: "<", gt: ">", quot: '"', "#34": '"', "#39": "'", nbsp: "\u00a0" };
	const unescape = (s) => s.replace(/&(amp|lt|gt|quot|#34|#39|nbsp);/g, (_, x) => signs[x]);
	const escape = (s) => s.replace(/[&<>"]/g, (x) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&#34;" })[x]);
	const plain = (s) => s.replace(/[\t\n\r\f]/g, " ").replace(/[\0-\x1f\x7f]/g, "");
	const size = (s) => new TextEncoder().encode(s).length;
	const leads = (x) => size(x) <= 2000 && !/[\0- \x7f"<>\\]/.test(x) && /^([/#]|https?:\/\/[^]|(mailto|tel):[^])/i.test(x);

	const read = (text) => {
		const blocks = [];
		let b, list;
		let look = 0;
		let link = "";
		const open = (kind) => blocks.push((b = [kind, []]));
		const add = (s, ...as) => {
			if (!b && !/[^ ]/.test(s)) return;
			if (!b) open("p");
			b[1].push([s, ...as]);
		};
		const tags = /<(\/?)(p|h2|h3|ul|ol|li|strong|em|u|s)>|<(br)>|<(\/a)>|<a href="([^"<>]*)">|[^<]+|</g;
		for (let m; (m = tags.exec(text)); ) {
			const [all, over, tag, br, a, href] = m;
			if (href && size(all) > 4000) {
				add("<", look, link);
				tags.lastIndex = m.index + 1;
			} else if (br) {
				if (!b) open("p");
				add("\n", 0, "");
			} else if (a) link = "";
			else if (href != null) link = leads(unescape(href)) ? unescape(href) : "";
			else if (!tag) add(plain(unescape(all)), look, link);
			else if (looks.includes(tag)) {
				const bit = 1 << looks.indexOf(tag);
				look = (look | bit) - (over && bit);
			} else {
				b = undefined;
				if (/l$/.test(tag)) list = over ? "" : tag;
				else if (!over) open(tag == "li" ? (list ||= "ul") : tag);
			}
		}
		return blocks;
	};

	const tidy = (blocks) => {
		let words = false;
		for (const b of blocks) {
			const runs = [];
			let space = true;
			const trim = () => {
				const last = runs[runs.length - 1];
				if (last && / $/.test(last[0]) && !(last[0] = last[0].slice(0, -1))) runs.pop();
			};
			for (let [s, look, link] of b[1]) {
				if (s == "\n") {
					trim();
					runs.push(["\n", 0, ""]);
					space = true;
					continue;
				}
				s = s.replace(/ +/g, " ");
				if (space) s = s.replace(/^ /, "");
				if (!s) continue;
				space = / $/.test(s);
				words ||= /[^ \u00a0]/.test(s);
				if (/h/.test(b[0])) look &= ~1;
				if (link) look &= ~4;
				runs.push([s, look, link]);
			}
			trim();
			if (runs.length && runs[runs.length - 1][0] == "\n") runs.pop();
			b[1] = runs;
		}
		return words ? blocks : [];
	};

	const write = (blocks) => {
		let html = "";
		let list = "";
		for (const [kind, runs] of blocks) {
			const now = /l$/.test(kind) ? kind : "";
			const tag = now ? "li" : kind;
			if (now != list) html += (list && `</${list}>`) + (now && `<${now}>`);
			list = now;
			html += `<${tag}>`;
			let open = [];
			const around = (tags) => {
				let same = 0;
				while (same < open.length && open[same] == tags[same]) same++;
				for (let i = open.length; i-- > same; ) html += `</${open[i].split(" ")[0]}>`;
				for (const x of tags.slice(same)) html += `<${x}>`;
				open = tags;
			};
			for (const [s, look, link] of runs) {
				around([...(link ? [`a href="${escape(link)}"`] : []), ...looks.filter((_, i) => look & (1 << i))]);
				html += s == "\n" ? "<br>" : escape(s);
			}
			around([]);
			if (!runs.length || runs[runs.length - 1][0] == "\n") html += "<br>";
			html += `</${tag}>`;
		}
		return html + (list && `</${list}>`);
	};

	// walk reads what an element shows. Browsers write bold words in several ways, and other
	// programs have more of them.
	const tags = { STRONG: 1, B: 1, EM: 2, I: 2, U: 4, INS: 4, S: 8, STRIKE: 8, DEL: 8 };
	const kinds = { H1: "h2", H2: "h2", H3: "h3", H4: "h3", H5: "h3", H6: "h3" };
	const silent = /^(script|style|template|noscript|noembed|noframes|title|iframe|object|textarea|select|svg|math|video|audio|canvas)$/i;
	const apart = /^(p|div|li|ul|ol|dl|dt|dd|h[1-6]|blockquote|pre|table|caption|tr|section|article|header|footer|main|aside|nav|figure|figcaption|address|form|fieldset|hr|details|summary)$/i;
	const seen = ({ tagName, style }, look) => {
		look |= tags[tagName] || 0;
		const { fontWeight: weight, fontStyle, textDecorationLine: line } = style || {};
		if (weight) look = (look & ~1) | (/bold/.test(weight) || weight >= 600);
		if (fontStyle) look = (look & ~2) | (fontStyle != "normal" && 2);
		if (/underline/.test(line)) look |= 4;
		if (/through/.test(line)) look |= 8;
		if (line == "none") look &= ~((tags[tagName] || 0) & 12);
		return look;
	};
	const walk = (root) => {
		const blocks = [];
		let b;
		const open = (kind) => blocks.push((b = [kind, []]));
		const visit = (x, look, link, list, item, head) => {
			for (const y of x.childNodes) {
				const { nodeType, tagName } = y;
				if (nodeType == 3) {
					const s = plain(y.data);
					if (!s) continue;
					if (!b && !/[^ ]/.test(s)) continue;
					if (!b) open(item || head || "p");
					b[1].push([s, look, link]);
				} else if (tagName == "BR") {
					if (!b) open(item || head || "p");
					b[1].push(["\n", 0, ""]);
				} else if (nodeType == 1 && !silent.test(tagName)) {
					const now = [seen(y, look), link, list, item, head];
					if (tagName == "A") {
						const href = (y.getAttribute("href") || "").trim();
						if (leads(href)) now[1] = href;
					}
					if (!apart.test(tagName)) {
						visit(y, ...now);
						// Cells of a table stand beside each other.
						if (/^T[DH]$/.test(tagName) && b) b[1].push([" ", 0, ""]);
						continue;
					}
					if (/^[UO]L$/.test(tagName)) now[2] = tagName.toLowerCase();
					if (tagName == "LI") now[3] = list || "ul";
					now[4] = kinds[tagName] || head;
					const before = blocks.length;
					b = undefined;
					visit(y, ...now);
					if (blocks.length == before && /^(P|LI|H\d)$/.test(tagName)) open(now[3] || now[4] || "p");
					b = undefined;
				}
			}
		};
		visit(root, 0, "", "", "", "");
		// Where a browser joins or ends two texts, it writes such a space in place of another
		// one that nobody would see there. Those inside of a text come from people.
		const space = (x) => x == " " || x == "\u00a0";
		for (const [, runs] of blocks) {
			const said = runs.map(([s]) => s);
			runs.forEach((run, i) => {
				const s = said[i];
				const before = (said[i - 1] || "").slice(-1);
				const after = (said[i + 1] || "").slice(0, 1);
				if (s[0] == "\u00a0" && !space(before) && !space(s[1] ?? after)) run[0] = " " + s.slice(1);
				if (s.length > 1 && s.endsWith("\u00a0") && !space(s.slice(-2, -1)) && !space(after)) run[0] = run[0].slice(0, -1) + " ";
			});
		}
		return blocks;
	};

	// build makes elements of a text that write has returned. It never asks the browser to
	// read HTML, so nothing else can come out of it.
	const build = (html) => {
		const top = document.createDocumentFragment();
		let at = top;
		for (const [, over, tag, href, words] of html.matchAll(/<(\/?)(\w+)(?: href="([^"]*)")?>|([^<]+)/g)) {
			if (words) at.append(unescape(words));
			else if (over) at = at.parentNode;
			else {
				const x = document.createElement(tag);
				if (href) x.setAttribute("href", unescape(href));
				at.append(x);
				if (tag != "br") at = x;
			}
		}
		return top;
	};
	const shown = (x) => write(tidy(walk(x)));

	//goweb:if rich.edit rich.format rich.link
	// What is known of each editor: its element x, its id and action, the text and the looks
	// that it said last, and where the cursor was, in place.
	const editors = new WeakMap();
	let listening = false;
	const doc = document;
	const run = (command, value) => doc.execCommand(command, false, value);
	// inside returns the editor of a node, if it is in one.
	const inside = (node) => {
		for (; node; node = node.parentNode) if (editors.has(node)) return editors.get(node);
	};
	const up = (s, test) => {
		const all = getSelection();
		let node = all.rangeCount && all.getRangeAt(0).startContainer;
		// Firefox can select the whole element, and not its text.
		if (node?.nodeType == 1) node = node.childNodes[all.getRangeAt(0).startOffset] || node;
		for (; node && node != s.x; node = node.parentNode) if (test(node.tagName)) return node;
	};
	const now = (s) => {
		const head = kinds[up(s, (x) => kinds[x])?.tagName];
		const list = up(s, (x) => /^[UO]L$/.test(x))?.tagName.toLowerCase();
		const link = up(s, (x) => x == "A");
		const on = ["bold", "italic", "underline", "strikeThrough"].map((x, i) => doc.queryCommandState(x) && !(i == 0 && head) && !(i == 2 && link) && looks[i]);
		return [...on, list || head, link && "a"].filter(Boolean).join(" ");
	};
	// tell says what is new in an editor.
	const tell = (s) => {
		const Value = shown(s.x);
		const Body = now(s);
		const OK = Value != s.text;
		if (!OK && Body == s.looks) return;
		s.text = Value;
		s.looks = Body;
		fire(s.action, { ID: s.id, Value: text(Value), Body, OK });
	};
	const moved = () => {
		const all = getSelection();
		const s = all.rangeCount && inside(all.getRangeAt(0).commonAncestorContainer);
		if (!s) return;
		s.place = all.getRangeAt(0).cloneRange();
		// The browser can say that the cursor has moved before it says that the text is new.
		if (doc.activeElement == s.x) setTimeout(() => s.x.isConnected && doc.activeElement == s.x && tell(s));
	};
	// back puts the cursor where it was before somebody pressed a button.
	const back = (id) => {
		const s = editors.get(find(id));
		if (!s) throw Error(`the element "${id}" is no editor: page code calls rich.Edit first`);
		const { x, place } = s;
		const all = getSelection();
		x.focus({ preventScroll: true });
		all.removeAllRanges();
		if (place && x.contains(place.commonAncestorContainer)) all.addRange(place);
		else {
			all.selectAllChildren(x);
			all.collapseToEnd();
		}
		return s;
	};
	// behind takes the space behind the words that somebody has chosen along with them. Chrome
	// loses it when other words come in their place, so it comes back with these. Within one
	// text, that would be another space than before, and nothing gets lost there.
	const behind = (x, apart) => {
		const all = getSelection();
		if (all.isCollapsed) return;
		const range = all.getRangeAt(0);
		let { endContainer: node, endOffset: at } = range;
		const block = (node) => node.parentNode.closest("p,h1,h2,h3,h4,h5,h6,li,div");
		if (node.nodeType != 3) return;
		if (at == node.length) {
			const texts = doc.createTreeWalker(x, NodeFilter.SHOW_TEXT);
			texts.currentNode = node;
			const next = texts.nextNode();
			if (!next || block(next) != block(node)) return;
			[node, at] = [next, 0];
		}
		if (!/[ \u00a0]/.test(node.data[at]) || !(apart || at + 1 == node.length)) return;
		range.setEnd(node, at + 1);
		all.removeAllRanges();
		all.addRange(range);
		return true;
	};
	const select = (node) => {
		const range = doc.createRange();
		range.selectNodeContents(node);
		getSelection().removeAllRanges();
		getSelection().addRange(range);
	};
	//goweb:end

	return {
		//goweb:if rich.edit
		"rich.edit": ({ ID: action, Name: id }) => {
			const x = find(id);
			const old = editors.get(x);
			if (old) {
				old.action = action;
				old.id = id;
				return;
			}
			const s = { x, id, action, text: shown(x), looks: "" };
			editors.set(x, s);
			x.contentEditable = "true";
			if (!x.hasAttribute("role")) {
				x.setAttribute("role", "textbox");
				x.setAttribute("aria-multiline", "true");
			}
			const start = () => {
				run("defaultParagraphSeparator", "p");
				run("styleWithCSS", false);
				// Without a paragraph, browsers put the first line right into the element.
				if (!x.firstElementChild && !x.textContent.trim()) {
					x.replaceChildren(build("<p><br></p>"));
					getSelection().collapse(x.firstChild, 0);
				}
			};
			attach(x, "focus", start);
			attach(x, "input", () => tell(s));
			attach(x, "keyup", () => tell(s));
			// What comes from somewhere else is made as plain as the rest.
			const insert = (data) => {
				const html = data.getData("text/html");
				let blocks = [];
				try {
					if (html) blocks = tidy(walk(new DOMParser().parseFromString(html, "text/html").body));
				} catch {
					// This page doesn't let code read HTML. So only the words come.
				}
				if (blocks.length) {
					const one = blocks.length == 1 && blocks[0][0] == "p";
					let clean = write(blocks);
					if (one) clean = clean.slice(3, -4);
					if (one && behind(s.x, /.>$/.test(clean))) clean += "&nbsp;";
					try {
						if (run("insertHTML", clean)) return;
					} catch {
						// The same.
					}
				}
				const words = data.getData("text/plain").replace(/\r\n?/g, "\n");
				if (words) run("insertText", words);
			};
			attach(x, "paste", (e) => {
				if (e.defaultPrevented) return;
				e.preventDefault();
				insert(e.clipboardData);
			});
			let own = false;
			attach(x, "dragstart", () => (own = true));
			attach(x, "dragend", () => (own = false));
			attach(x, "drop", (e) => {
				if (own || e.defaultPrevented) return;
				e.preventDefault();
				const { clientX, clientY, dataTransfer } = e;
				const at = doc.caretPositionFromPoint?.(clientX, clientY);
				const range = at ? [at.offsetNode, at.offset] : ((at) => at && [at.startContainer, at.startOffset])(doc.caretRangeFromPoint?.(clientX, clientY));
				x.focus();
				if (range && x.contains(range[0])) getSelection().collapse(...range);
				insert(dataTransfer);
			});
			if (doc.activeElement == x) start();
			if (!listening) attach(doc, "selectionchange", moved);
			listening = true;
		},
		//goweb:end
		//goweb:if rich.set
		"rich.set": ({ ID, Text }) => {
			const x = find(ID);
			const html = write(tidy(read(Text)));
			const fine = shown(x) == html;
			//goweb:if rich.edit
			const s = editors.get(x);
			if (s) s.text = html;
			if (fine) return;
			if (s) s.place = undefined;
			if (s && !html) return x.replaceChildren(build("<p><br></p>"));
			//goweb:end
			if (!fine) x.replaceChildren(build(html));
		},
		//goweb:end
		//goweb:if rich.format
		"rich.format": ({ ID, Name: how }) => {
			const s = back(ID);
			const on = now(s).split(" ");
			const list = on.find((x) => /^[uo]l$/.test(x));
			const head = on.find((x) => /^h/.test(x));
			const lists = { ul: "insertUnorderedList", ol: "insertOrderedList" };
			const inline = { strong: "bold", em: "italic", u: "underline", s: "strikeThrough", undo: "undo", redo: "redo" };
			if (how == "strong" && head) return;
			if (inline[how]) run(inline[how]);
			else if (lists[how]) {
				if (head) run("formatBlock", "<p>");
				run(lists[how]);
			} else {
				if (list) run(lists[list]);
				if (how == "plain") {
					run("removeFormat");
					run("unlink");
				}
				if (how != "plain" || head) run("formatBlock", how == "plain" || how == head ? "<p>" : `<${how}>`);
			}
			moved();
			tell(s);
		},
		//goweb:end
		//goweb:if rich.link
		"rich.link": ({ ID, Text: address }) => {
			const s = back(ID);
			const all = getSelection();
			const link = up(s, (x) => x == "A");
			if (link && (all.isCollapsed || !address)) select(link);
			if (!address) run("unlink");
			else if (leads(address)) {
				if (all.isCollapsed) {
					const words = address.replace(/^(https?:\/\/|mailto:|tel:)/i, "");
					run("insertText", words);
					const { anchorNode: node, anchorOffset: end } = all;
					if (node.nodeType == 3 && end >= words.length) all.setBaseAndExtent(node, end - words.length, node, end);
				}
				run("createLink", address);
			}
			const made = up(s, (x) => x == "A");
			all.collapseToEnd();
			// Firefox 79 puts the cursor behind the link, and then nobody could change that.
			if (made && !up(s, (x) => x == "A")) all.collapse(made, made.childNodes.length);
			moved();
			tell(s);
		},
		//goweb:end
	};
};
