// The address of a page, Back, links that page code answers, and places in a page.
// The small pages are those of internal/conform/parts/address.go.
import { eventually, is, NotHere, ok, sleep, until } from "../lib.mjs";
import { send } from "./events.mjs";
import { compare } from "./parts.mjs";

/** Waits until the page has this address. */
export const at = (page, address) => until(page, "the address " + address, (address) => location.href.slice(location.origin.length) == address, address);

/** Tells the page Moves what to do, and returns the address and the place that it has
 * right after that. */
const does = (page, what) =>
	page.evaluate((what) => {
		field.value = what;
		field.dispatchEvent(new Event("change", { bubbles: true }));
		return { address: location.href.slice(location.origin.length), y: scrollY };
	}, what);

/** Tells the page Moves what to do, and waits for the address that it has then. */
export const moves = async (page, what, address) => {
	await does(page, what);
	await at(page, address);
};

const back = async (page, address) => {
	await page.evaluate(() => void history.back());
	await at(page, address);
};

/** How many pages the browser's history has. */
const visited = (page) => page.evaluate(() => history.length);

/** Follows links as a mouse does, and returns those that the page has answered. The
 * others would lead away, so a listener that comes last holds them back. */
const answered = async (page, ids, init) => {
	const taken = [];
	for (const id of ids) {
		await page.evaluate(() => {
			addEventListener("click", (e) => ((globalThis.answered = e.defaultPrevented), e.preventDefault()), { once: true });
		});
		await send(page, id, "MouseEvent", "click", init);
		if (await page.evaluate(() => globalThis.answered)) taken.push(id);
	}
	return taken;
};

/** Makes a browser refuse new addresses, as all of them do after too many: silently,
 * or with an error as in Safari. */
const refuse = () => {
	for (const name of ["pushState", "replaceState"]) {
		const real = History.prototype[name];
		History.prototype[name] = function (...args) {
			if (globalThis.refuses == "aloud") throw new DOMException("too many", "SecurityError");
			if (!globalThis.refuses) real.apply(this, args);
		};
	}
};

/** Goes back to a page that the browser loads again, or loads this one again if far is
 * 0, and waits until its code has run. */
const again = async (page, address, far = 1) => {
	await page.evaluate((far) => {
		globalThis.before = true;
		// The page can be gone at once, and this has to be answered first.
		setTimeout(() => history.go(-far), 50);
	}, far);
	await until(page, "loading the page again", () => !globalThis.before && globalThis.gowebSteps?.length > 0);
	await at(page, address);
};

const top = (page, id) => page.evaluate((id) => Math.round(document.getElementById(id).getBoundingClientRect().top), id);

const moving = "/parts/Moves/";
const pages = {
	Address: {
		at: "?size=L&size=M&a=%2B+b&bad=%zz&=&q=\u00e4 \u20ac&+#top%20\u00e4",
		shows: "open /parts/Address/?size=L&size=M&a=%2B+b&bad=%zz&=&q=%C3%A4%20%E2%82%AC&+#top%20%C3%A4 /parts/Address/ =&+=&a=%2B+b&q=%C3%A4+%E2%82%AC&size=L&size=M top \u00e4",
		check: async (page) => ok(await page.evaluate(() => out.title == location.origin), "the website that page code sees"),
	},
	"Address, with nothing behind it": { shows: "open /parts/Address/ /parts/Address/  " },
	// Relative addresses count from the one that the page has by then.
	Moves: {
		act: async (page) => {
			const before = await visited(page);
			await moves(page, "push=?a=1", moving + "?a=1");
			await moves(page, "push=?", moving);
			await moves(page, "push=/shoes/M?b=1", "/shoes/M?b=1");
			await moves(page, "push=L", "/shoes/L");
			for (const same of ["", "L", "/shoes/L?#"]) await moves(page, "push=" + same, "/shoes/L");
			for (const other of ["https://other.example/", "//other.example/", "mailto:ann@shop.example", "javascript:alert(1)", "http://["]) await moves(page, `push=${other} replace=${other}`, "/shoes/L");
			// Nothing waits for an address that no page of this website can have.
			is((await does(page, "push=?c")).address, "/shoes/L?c", "the address right after that");
			await moves(page, "replace=../hats/", "/hats/");
			is(await visited(page), before + 5, "pages to which Back can lead");
			for (const address of ["/shoes/L", "/shoes/M?b=1", moving, moving + "?a=1", moving]) await back(page, address);
			await moves(page, "push=L", moving + "L");
		},
		shows: ["/shoes/L /shoes/L  ", "/shoes/M?b=1 /shoes/M b=1 ", moving + " /parts/Moves/  ", moving + "?a=1 /parts/Moves/ a=1 ", moving + " /parts/Moves/  "].map((s) => "now " + s).join("|"),
	},
	// Only what has a path counts from there.
	"Moves, with a base element": {
		serve: (site) => (site.fault = ({ path }) => (path == moving ? { change: (page) => Buffer.from(page.toString().replace("<title>", '<base href="/far/away/"><title>')) } : {})),
		act: async (page) => {
			for (const [to, address] of [["?a", moving + "?a"], ["", moving + "?a"], ["#b", moving + "?a#b"], ["L", "/far/away/L"], ["?c", "/far/away/L?c"], ["/shoes", "/shoes"], ["../M", "/far/M"]]) {
				is((await does(page, "push=" + to)).address, address, "the address after " + to);
			}
		},
	},
	// The part behind # belongs to the browser, too: it scrolls there.
	"Moves, to places in the page": {
		act: async (page) => {
			const go = async (what, n) => {
				await what();
				await until(page, `${n} events`, (n) => out.textContent.split("|").length == n, n);
			};
			await go(() => page.click("#place"), 2);
			await go(() => page.click("#start"), 4);
			await moves(page, "push=#form", moving + "#form");
			await go(() => page.evaluate(() => void history.back()), 6);
			await go(() => page.evaluate(() => void history.back()), 8);
		},
		shows: [`#list ${moving}  list`, `# ${moving}  `, `# ${moving}  `, `#list ${moving}  list`].flatMap((s) => ["now ", "place "].map((name) => name + moving + s)).join("|").replace(/#(?= )/g, ""),
	},
	"Moves, and asks the server": {
		serve: (site) => (site.extra["/shoes/reply.json"] = "shoes"),
		act: async (page) => {
			await moves(page, "fetch=reply.json", moving);
			await until(page, "the first reply", () => out.textContent);
			await moves(page, "push=/shoes/M fetch=reply.json", "/shoes/M");
		},
		shows: "reply reply.json  ok 200 hello|reply reply.json  ok 200 shoes",
	},
	// Each browser refuses more than some 100 or 200 addresses within seconds.
	"Moves, when the browser refuses": {
		scripts: [refuse],
		act: async (page) => {
			const refuses = (how) => page.evaluate((how) => void (globalThis.refuses = how), how);
			for (const how of ["silently", "aloud"]) {
				const before = await visited(page);
				await refuses(how);
				for (const what of ["push=?a", "push=?b", "replace=?" + how]) await moves(page, what, moving);
				await sleep(1200);
				await refuses("");
				await at(page, moving + "?" + how);
				if (how == "silently") is(await visited(page), before + 1, "pages to which Back can lead");
				await back(page, moving);
			}
			// Nobody wants an address any more after Back.
			await moves(page, "push=?c", moving + "?c");
			await refuses("silently");
			await moves(page, "push=?d", moving + "?c");
			await back(page, moving);
			await refuses("");
			await sleep(1200);
			await at(page, moving);
		},
		shows: `now ${moving} ${moving}  |`.repeat(3).slice(0, -1),
		// Another script puts the next page in the place of this one, which still wants an address.
		check: async (page) => {
			await page.evaluate(() => void (globalThis.refuses = "silently"));
			await moves(page, "push=?e", moving);
			await page.evaluate(() => {
				document.body.replaceWith(document.createElement("body"));
				globalThis.refuses = "";
			});
			await sleep(1200);
			await at(page, moving);
		},
	},
	// One of its addresses is loaded again, and it's still the same page.
	"Moves, loaded again": {
		act: async (page) => {
			await moves(page, "push=?a push=?b", moving + "?b");
			await again(page, moving + "?b", 0);
			await back(page, moving + "?a");
			await back(page, moving);
		},
		shows: `now ${moving}?a ${moving} a= |now ${moving} ${moving}  `,
	},
	// There is a new version by now, or another script has put a page in this one's place.
	"Moves, and is another page": {
		act: async (page) => {
			await page.evaluate(() => void history.replaceState({ goweb: ["another", 1, 2] }, ""));
			await moves(page, "push=?a", moving + "?a");
		},
		check: async (page) => {
			await again(page, moving);
			// Another script gets the same page once more, and nobody has gone back to it.
			await moves(page, "push=?b push=?c", moving + "?c");
			await back(page, moving + "?b");
			const run = await page.evaluate(() => goweb.dataset.run);
			await page.evaluate(async () => {
				const next = new DOMParser().parseFromString(await (await fetch(location.href)).text(), "text/html");
				const old = [...document.body.childNodes];
				document.body.append(...next.body.childNodes);
				old.forEach((x) => x.remove());
			});
			await until(page, "the page starting anew", (run) => ![run, undefined].includes(document.getElementById("goweb")?.dataset.run), run);
			is(await page.evaluate(() => field.value), "old", "the field of the new page");
		},
	},
	// Another script takes the page away, and somebody goes back to one of its addresses.
	"Moves, and is taken away": {
		check: async (page) => {
			await moves(page, "push=?a push=?b", moving + "?b");
			await back(page, moving + "?a");
			await page.evaluate(() => {
				document.body.replaceWith(document.createElement("body"));
				history.pushState(null, "", "/other");
			});
			await again(page, moving + "?a");
			is(await page.evaluate(() => field.value), "push=?a push=?b", "what was written before");
		},
	},
	// The server has another page for an address that page code has made. One of these makes
	// addresses, too, and the other knows nothing of that.
	"Moves, to addresses of other pages": {
		check: async (page) => {
			const from = (address) => until(page, "the page " + address, (address) => document.getElementById("goweb").dataset.code.startsWith(address), address);
			for (const other of ["/parts/Address/", "/parts/Visits/"]) {
				await moves(page, "push=" + other, other);
				await again(page, other, 0);
				await from(other);
				await again(page, moving);
				await from(moving);
			}
			is(await page.evaluate(() => out.textContent), "", "what the page Moves has heard");
		},
	},
	"Moves, 300 times": {
		act: async (page) => {
			for (let n = 0; n < 300; n += 100) await page.evaluate((all) => ((field.value = all), field.dispatchEvent(new Event("change", { bubbles: true })), undefined), Array.from({ length: 100 }, (_, i) => `replace=?n=${n + i}`).join(" "));
			await at(page, moving + "?n=299");
		},
	},
	"Moves, up and down": {
		act: async (page) => {
			const y = () => page.evaluate(() => scrollY);
			// A browser can round to whole pixels.
			const near = (got, want, what) => ok(Math.abs(got - want) < 2, `${what}: got ${got}, want ${want}`);
			await moves(page, "focus=field to=form", moving);
			ok(Math.abs(await top(page, "form")) < 2, "page code has scrolled to another place"); // a part of a pixel can be missing
			is(await page.evaluate(() => document.activeElement.id), "field", "the focus after that");
			const far = await y();
			await moves(page, "push=?a", moving + "?a");
			near(await top(page, "form"), 0, `the form after a new address of the same page, which stood at ${far} and now at ${await y()}`);
			await page.evaluate(() => void (document.documentElement.style.scrollBehavior = "smooth"));
			is(await does(page, "push=/shoes"), { address: "/shoes", y: 0 }, "the place right after an address with another path");
			await page.evaluate(() => void (document.documentElement.style.scrollBehavior = ""));
			await moves(page, "reveal=end", "/shoes");
			const { below, down } = await page.evaluate(() => ({ below: Math.round(innerHeight - end.getBoundingClientRect().bottom), down: scrollY }));
			ok(down > 1000 && below >= -1 && below < 20, `the end of the page isn't at the lower edge of the window: ${below}`);
			await moves(page, "reveal=end replace=/caps", "/caps");
			near(await y(), down, "the place when all of it shows already, and after an address in the place of this one");
			await moves(page, "to=", "/caps");
			is(await y(), 0, "the beginning of the page");
			await moves(page, "replace=/hats to=end", "/hats");
			ok((await y()) > 1000, "scrolling behind a new address");
			// A field that gets the focus shows, unless page code scrolls to something else after that.
			// WebKit does that a moment later, and only shows what stands in the field, and not its edge.
			const shows = (...ids) =>
				until(page, ids.join(" and ") + " in the window", (ids) => ids.every((id) => {
					const { top, bottom } = document.getElementById(id).getBoundingClientRect();
					return top > -5 && bottom < innerHeight + 5;
				}), ids);
			await moves(page, "to=end focus=text", "/hats");
			await shows("text");
			await moves(page, "to=end", "/hats");
			await moves(page, "focus=field reveal=text", "/hats");
			await shows("field", "text");
		},
	},
	// After Back, a browser can't scroll to where somebody was before the page is long enough again.
	"Moves, and gets longer": {
		act: async (page) => {
			const y = () => page.evaluate(() => Math.round(scrollY));
			const tall = (px) => page.evaluate((px) => void (room.style.height = px + "px"), px);
			const goes = async (to) => {
				await page.evaluate((to) => scrollTo(0, to), to);
				await until(page, `the place ${to}`, (to) => Math.round(scrollY) == to, to);
			};
			const returns = () => until(page, "the place where the page was", () => Math.round(scrollY) == 2500);
			/** Goes on from ?a, 2500 pixels down, and comes back when the page is shorter than that. */
			const leaves = async () => {
				await tall(3000);
				await goes(2500);
				await moves(page, "push=?b", moving + "?b");
				await goes(0);
				await tall(300);
				await back(page, moving + "?a");
				await sleep(50);
				// The event about that comes with one of the next pictures.
				await page.evaluate(() => new Promise((f) => requestAnimationFrame(() => requestAnimationFrame(f))));
				ok((await y()) < 2000, "the page is long enough at once");
			};
			/** The page is as long as before, and stays where it is. */
			const stays = async (when) => {
				const before = await y();
				await tall(3000);
				await sleep(150);
				is(await y(), before, "the place " + when);
			};
			await moves(page, "replace=?a", moving + "?a");
			await leaves();
			await page.evaluate(() => {
				document.documentElement.style.scrollBehavior = "smooth";
				// The event about the place where it is now can still be on its way.
				const now = Math.round(scrollY);
				globalThis.places = [];
				addEventListener("scroll", () => Math.round(scrollY) == now || places.push(Math.round(scrollY)));
			});
			await tall(3000);
			await returns();
			await until(page, "hearing of that", () => places.length > 0); // a slow phone says it later
			await sleep(50);
			is(await page.evaluate(() => [...new Set(places)]), [2500], "the places on the way back");
			await page.evaluate(() => void (document.documentElement.style.scrollBehavior = ""));
			await goes(300);
			await tall(4000);
			await sleep(150);
			is(await y(), 300, "the place when the page gets longer once more");
			// It's long enough all the time.
			await goes(2500);
			await moves(page, "push=?b", moving + "?b");
			await goes(0);
			await back(page, moving + "?a");
			await returns();
			await goes(300);
			await stays("after the page has got shorter");
			// Whoever does something by then stays where they are.
			for (const on of ["wheel", "touchstart", "mousedown", "keydown"]) {
				await leaves();
				await page.evaluate((on) => void document.body.dispatchEvent(new Event(on, { bubbles: true })), on);
				await stays("after " + on);
			}
			await leaves();
			await moves(page, "to=", moving + "?a");
			await stays("to which page code has scrolled");
			// The page goes on by itself, and somebody comes back once more.
			await leaves();
			await moves(page, "push=?c", moving + "?c");
			await stays("at a new address");
			await goes(0);
			await tall(300);
			await back(page, moving + "?a");
			await sleep(50);
			await page.evaluate(() => void history.forward());
			await at(page, moving + "?c");
			await back(page, moving + "?a");
			await tall(3000);
			await returns();
		},
		shows: [..."aaaaaaaaaca"].map((name) => `now ${moving}?${name} ${moving} ${name}= `).join("|"),
		// The next page isn't this one's business.
		check: async (page) => {
			await page.evaluate(() => (scrollTo(0, 2500), undefined));
			await moves(page, "push=?b", moving + "?b");
			await page.evaluate(() => (scrollTo(0, 0), (room.style.height = "300px"), history.back()));
			await at(page, moving + "?a");
			// Chrome scrolls with the next picture that it draws, and that must not be in the next page.
			await page.evaluate(() => new Promise((f) => requestAnimationFrame(() => requestAnimationFrame(f))));
			await page.evaluate(() => document.body.replaceWith(Object.assign(document.createElement("body"), { innerHTML: '<p style="height: 5000px">Another page</p>' })));
			await sleep(150);
			ok((await page.evaluate(() => Math.round(scrollY))) < 2000, "the next page is where this one was");
		},
	},
	Search: {
		at: "?q=old",
		act: async (page) => {
			const before = await visited(page);
			await page.fill("#field", "a & b\u00e4");
			await at(page, "/parts/Search/?q=a+%26+b%C3%A4");
			await page.fill("#field", "");
			await at(page, "/parts/Search/");
			is(await visited(page), before, "pages to which Back can lead");
		},
		shows: "open /parts/Search/?q=old /parts/Search/ q=old ",
	},
	Anchors: {
		act: async (page) => {
			await page.click("#place");
			await page.click("#start");
		},
		shows: "place list|place ",
	},
	Closes: {
		act: async (page) => {
			await page.evaluate(() => void history.pushState(null, "", "?more"));
			await page.click("#button");
			await at(page, "/parts/Closes/");
		},
		shows: "back|closed",
	},
	// The others belong to the browser: places in the page, other tabs, downloads, other
	// websites, text that somebody can write in, and pictures.
	Menu: {
		act: async (page) => {
			const all = ["shoes", "word", "same", "self", "odd%", "place", "start", "tab", "file", "mail", "away", "nowhere", "written", "corner", "letters", "outside"];
			is(await answered(page, all), ["shoes", "word", "same", "self", "odd%", "corner"], "the links that page code answers");
			for (const key of ["ctrlKey", "metaKey", "shiftKey", "altKey"]) is(await answered(page, ["shoes"], { [key]: true }), [], "answering a link with " + key);
			// Another script has done something with this click already.
			await page.evaluate(() => shoes.addEventListener("click", (e) => e.preventDefault(), { once: true }));
			await send(page, "shoes", "MouseEvent", "click");
			// A file that the page has made has an address with the name of the website in it.
			await page.evaluate(() => void (document.getElementById("self").href = URL.createObjectURL(new Blob(["text"]))));
			is(await answered(page, ["self"]), [], "answering a link to a file");
		},
		shows: "go shoes /shoes?size=L#top|go near /parts/Menu/?size=M|go same /parts/Menu/|go self /self|go odd% /%?%#%|go corner /corner",
	},
	// The browser has followed such a link already, and the server takes its time.
	"Menu, faster than its code": {
		how: { waitUntil: "commit" },
		serve: (site) => (site.fault = ({ path }) => (path.startsWith("/shoes") ? { status: 204 } : {})),
		scripts: [() => top == self && document.addEventListener("readystatechange", () => document.readyState == "interactive" && document.getElementById("shoes")?.click())],
		act: async (page, open, site) => {
			await eventually("the browser following the link", () => site.log.some(({ path }) => path.startsWith("/shoes")));
			await sleep(200);
			await send(page, "near", "MouseEvent", "click");
		},
		shows: "go near /parts/Menu/?size=M",
	},
	Visits: {
		act: async (page) => {
			await page.click("#outside");
			await at(page, "/outside");
			is(await page.evaluate(() => document.activeElement.id), "title", "the focus on the next page");
			await page.click("#near");
			await at(page, "/outside?size=M");
			await page.evaluate(() => (near.href = "/outside?size=M"));
			await page.click("#near"); // it leads to where the page is
			await back(page, "/outside");
			await back(page, "/parts/Visits/");
		},
		shows: "go /outside|go /outside?size=M|go /outside?size=M|now /outside|now /parts/Visits/",
		check: async (page, open, site) => {
			// The page has stopped, and its links still work, and Back, too.
			await page.click("#outside");
			await at(page, "/outside");
			await page.evaluate(() => {
				document.getElementById("goweb-stopped").remove();
				document.getElementById("title").remove();
			});
			await page.click("#near");
			await until(page, "the page stopping", () => qa.problems.length > 0);
			// Another script made these addresses, and sees to them itself.
			await page.evaluate(() => {
				globalThis.before = true;
				history.pushState(null, "", "?own");
				history.pushState(null, "", "?more");
				history.back();
			});
			await at(page, "/outside?own");
			await sleep(300);
			ok(await page.evaluate(() => globalThis.before), "the page was loaded again");
			await again(page, "/parts/Visits/", 3);
		},
	},
	// After Back, the list only comes with the answer of the server.
	Shelf: {
		serve: (site) => (site.fault = ({ path }) => (path.endsWith("/reply.json") ? { wait: sleep(400) } : {})),
		act: async (page) => {
			const books = () => until(page, "the books", () => document.querySelectorAll("#list li").length >= 100);
			await books();
			await page.evaluate(() => scrollTo(0, 700));
			await until(page, "the place further down", () => Math.round(scrollY) == 700);
			await page.evaluate(() => void book70.click());
			await at(page, "/parts/Shelf/?book=70");
			is(await page.evaluate(() => document.querySelectorAll("#list li").length), 0, "books on the page of one book");
			await back(page, "/parts/Shelf/");
			await books();
			await until(page, "the place where the page was", () => Math.round(scrollY) == 700);
		},
		shows: "books|book /parts/Shelf/?book=70|now /parts/Shelf/|books",
	},
	// Without the list, the page is long enough already, and the list comes in above.
	"Shelf, above much more": {
		serve: (site) => (site.fault = ({ path }) => (path.endsWith("/reply.json") ? { wait: sleep(400) } : {})),
		act: async (page) => {
			const books = () => until(page, "the books", () => document.querySelectorAll("#list li").length >= 100);
			await books();
			await page.evaluate(() => {
				document.body.insertAdjacentHTML("beforeend", '<p style="height: 5000px">More</p>');
				scrollTo(0, 2500);
				book70.click();
			});
			await at(page, "/parts/Shelf/?book=70");
			await back(page, "/parts/Shelf/");
			await books();
			await sleep(300);
			is(await page.evaluate(() => Math.round(scrollY)), 2500, "the place where the page was");
			// All of it is there now, so it stays where somebody goes.
			await page.evaluate(() => scrollTo(0, 300));
			await until(page, "another place", () => Math.round(scrollY) == 300);
			await page.evaluate(() => document.body.insertAdjacentHTML("beforeend", '<p style="height: 100px">More</p>'));
			await sleep(150);
			is(await page.evaluate(() => Math.round(scrollY)), 300, "the place when the page gets longer once more");
		},
		shows: "books|book /parts/Shelf/?book=70|now /parts/Shelf/|books",
	},
	Chat: {
		act: async (page) => {
			await page.click("#field");
			const place = await page.evaluate(() => Math.round(scrollY));
			for (let i = 0; i < 12; i++) await page.keyboard.press("Enter");
			await until(page, "the last line", () => document.querySelectorAll("#list li").length == 13);
			is(await page.evaluate(() => Math.round(scrollY)), place, "the place of the page, whose list shows already");
			const [above, below] = await page.evaluate(() => {
				const [box, line] = [list, line12].map((x) => x.getBoundingClientRect());
				return [line.top - box.top, box.bottom - line.bottom];
			});
			ok(above >= -1 && below >= -1, `the last line stands outside of the list: ${above} ${below}`);
			is(await page.evaluate(() => document.activeElement.id), "field", "the focus");
			await page.click("#button");
			await until(page, "the title", () => Math.abs(document.getElementById("title").getBoundingClientRect().top) < 40);
		},
	},
	Links: {
		act: async (page) => {
			await page.click("#near");
			await at(page, "/parts/Links/?size=M");
			await back(page, "/parts/Links/");
		},
		shows: "go /parts/Links/?size=M|now /parts/Links/|",
	},
	// The addresses of its files count from the folder of the page, and it has left that
	// before the code of an action comes.
	Far: {
		serve: (site) => {
			site.fault = ({ path }) => (path == "/parts/Far/" ? { change: (page) => Buffer.from(page.toString().replaceAll('"/parts/Far/', '"')) } : /^\/parts\/Far\/.*constructor/.test(path) ? { status: 500 } : {});
		},
		act: async (page) => {
			await page.click("#button");
			await at(page, "/deep/er/");
			await page.click("#press");
			await until(page, "the code of the first", () => out.textContent.includes("one: "));
			await page.click("#none");
		},
		shows: "loading twin|one: the first twin|loading constructor|constructor failed|",
	},
	// The code of this page doesn't come, so the browser does what it does without it.
	"Links, without their code": {
		serve: (site) => {
			site.maxAge = 0; // so the browser asks for it each time
			site.extra["/self"] = "<!doctype html><title>Another page</title>";
			site.fault = ({ path }) => (site.broken && /constructor/.test(path) ? { status: 500 } : {});
		},
		act: async (page, open, site) => {
			await page.click("#near");
			await at(page, "/parts/Links/?size=M");
			await again(page, "/parts/Links/?size=M", 0);
			site.broken = true;
			await again(page, "/parts/Links/");
			await page.evaluate(() => void (globalThis.before = true));
			await page.click("#self");
			await until(page, "following the link", () => !globalThis.before && location.pathname == "/self");
			await page.goto(site.url + "parts/Links/");
			await until(page, "opening the page", () => globalThis.gowebSteps?.length > 0);
		},
	},
};

export default [
	{
		id: "address",
		area: "Correctness",
		name: `Page code reads the address and changes it, answers links, goes back and scrolls, in ${Object.keys(pages).length} small pages, with the same steps as native Go`,
		run: (t) => compare(t, pages),
	},
];
