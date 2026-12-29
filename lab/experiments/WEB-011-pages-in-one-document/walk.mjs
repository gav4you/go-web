// Takes one visitor on a way through the shop, and says what is different from another one's.
import { sleep } from "../WEB-002-ordinary-pages/chrome.mjs";

// What a visitor sees and has typed, and what is saved. ready says that nothing is on its way any more: the code
// of the page has started, or the page says that it stopped.
const look = `(() => {
	const stopped = !!document.getElementById("goweb-stopped")?.offsetHeight, waiting = !!document.getElementById("goweb-waiting");
	const own = location.pathname.split("/").slice(0, 3).join("/");
	return {
		page: document.getElementById("here")?.textContent,
		left: document.getElementById("here")?.left,
		address: location.pathname.split("/")[4] + location.search,
		ready: document.readyState == "complete" && !document.querySelector("[data-turbo-preview], .htmx-request, .htmx-swapping, .htmx-settling") && (stopped || !waiting),
		told: stopped || waiting,
		text: [...document.querySelectorAll("main p, main li")].filter((x) => x.offsetHeight && !x.id.startsWith("goweb")).map((x) => x.textContent).join(" | "),
		// Turbo and HTMX forget in their own ways what somebody typed on a page without Go code.
		fields: document.getElementById("goweb") ? [...document.querySelectorAll("main input, main textarea")].map((x) => x.value).join(" | ") : "",
		saved: Object.keys(localStorage).filter((key) => key.startsWith(own)).sort().map((key) => key.split("/").pop() + " " + localStorage[key]).join(" | "),
	};
})()`;

// different gives the first look at which something is different, and what.
export const different = (now, right) => {
	for (let i = 0; i < Math.max(now.length, right.length); i++) {
		const what = Object.keys({ ...right[i], ...now[i] }).filter((key) => now[i]?.[key] !== right[i]?.[key]);
		if (what.length) return { look: i, told: !!now[i]?.told, what: what.map((key) => `${key}: ${JSON.stringify(now[i]?.[key])} instead of ${JSON.stringify(right[i]?.[key])}`) };
	}
};

/**
 * Takes the steps of one way, and gives what the visitor saw at each look. With right, it ends when something is
 * different from that, and gives what. base is the address of the shop for this visitor.
 */
export const walk = async (browser, base, steps, right) => {
	const server = (path, method = "POST") => fetch(base + path, { method }).then((r) => r.text());
	const log = async () => (await server("log", "GET")).split("\n").filter(Boolean);
	// A slow computer can take so long to type a word, or to leave after it, that the page has stored its first
	// letters by then, or all of it. So only the whole text counts, and that it comes once.
	const whole = (lines) =>
		lines
			.map((line) => line.replace("notes left with ", "notes stored "))
			.filter((line, i, all) => !(line.startsWith("notes stored ") && all[i + 1]?.startsWith(line) && all[i + 1] != line));
	const t = await browser.tab();
	// The addresses that Back and Forward lead to.
	const history = [];
	let at = -1;
	const goes = (address) => (history.splice(++at), history.push(address));
	const title = () => history[at].replace("?for=", " for ");
	// leave marks the page that somebody leaves, because the next one can have the same name and address.
	let left = 0;
	const leave = () => t.run(`void (document.getElementById("here").left = ${++left})`);
	const there = () => t.until(`document.getElementById("here")?.textContent == ${JSON.stringify(title())} && document.getElementById("here").left != ${left} && !document.querySelector("[data-turbo-preview], .htmx-swapping, .htmx-settling")`);
	// settled waits until the page is there, and nothing changes any more.
	const settled = async () => {
		let now, before;
		for (const end = Date.now() + 3000; Date.now() < end; await sleep(60)) {
			now = await t.now(look).catch(() => {}); // the page can go away meanwhile
			const text = JSON.stringify(now);
			if (now?.ready && now.page == title() && now.address == history[at] && now.left != left && text == before) break;
			before = text;
		}
		return now || {};
	};
	// The page goes away a moment later, so that the driver gets its answer before.
	const later = async (what) => {
		await leave();
		await t.run(`void setTimeout(() => ${what}, 50)`);
		await sleep(350); // an old copy of the page can be there for a moment
	};
	const away = (n) => {
		at += n;
		return later(`history.go(${n})`);
	};
	const does = {
		open: async (page) => {
			goes(page + "?for=Ada");
			await t.go(`${base}pages/${page}/?for=Ada`);
		},
		go: async (page) => {
			goes(page == "shop2" ? "shop?for=Bob" : page + "?for=Ada");
			await leave();
			await t.click("to-" + page);
		},
		back: () => away(-1),
		forward: () => away(1),
		press: (id) => t.click(id),
		key: (key) => t.press(key),
		type: async (id, text) => {
			await t.click(id);
			await t.type(text);
		},
		enter: async (id, text) => {
			// What is left of a text on a page without Go code isn't the question.
			if (id == "name") await t.run("void (document.getElementById('name').value = '')");
			await does.type(id, text);
			if (id == "name") await leave();
			await t.press("Enter");
			if (id == "name") goes("plain?for=Bob"); // where the server leads after an order
		},
		wait: (ms) => sleep(ms),
		reload: async () => {
			await there();
			await later("location.reload()");
		},
		slow: () => server("slow"),
		// Between "hold" and "release", no code arrives. "there" waits for the page, maybe without its code.
		hold: () => server("hold"),
		release: () => server("release"),
		there,
	};
	const seen = [];
	try {
		for (const [what, ...rest] of steps) {
			if (what != "look") {
				await does[what](...rest);
				continue;
			}
			const { page, told, text, fields, saved } = await settled();
			seen.push({ page, told, text, fields, saved, server: whole((await log()).filter((line) => !line.endsWith(" tick"))).join(", ") });
			const wrong = right && different(seen, right.slice(0, seen.length));
			if (wrong) return wrong;
		}
		// The clock tells the server its page, too, in the address.
		const from = new Set((await log()).filter((line) => line.endsWith(" tick")));
		if (steps.some(([what]) => what == "slow")) seen.push({ clock: [...from].join(", ") });
		// Nothing of a page may go on when it is gone.
		await sleep(150);
		const ticks = async () => (await log()).filter((line) => line.endsWith("tick")).length;
		const before = await ticks();
		await sleep(400);
		if (!title().startsWith("clock") && (await ticks()) > before) seen.push({ clock: "goes on" });
	} finally {
		await t.close();
	}
	return right ? different(seen, right) : seen;
};
