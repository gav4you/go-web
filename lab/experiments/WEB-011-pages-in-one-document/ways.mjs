// The ways of visitors through the shop. A step is one of the functions called "does" in walk.mjs, and "look"
// writes down what the visitor sees.
// Most visitors come from a page without any code.
const way = (name, ...steps) => ({ name, steps: (steps[0].startsWith("open") ? steps : ["open plain", ...steps]).map((step) => step.split(" ")) });

export const ways = [
	way("every page once, and all the way back", ...["shop", "basket", "notes", "search", "clock", "help", "plain"].flatMap((page) => ["go " + page, "look"]), ...Array(7).fill(["back", "look"]).flat()),
	way("back and forward", "go shop", "look", "go basket", "look", "back", "look", "forward", "look", "back", "back", "look", "forward", "look"),
	way("things from the shop are in the basket, also on the second visit", "go shop", "look", "press apple", "press pear", "look", "go basket", "look", "press remove", "look", "go shop", "look", "press pear", "press pear", "go basket", "look", "go shop", "look"),
	way("back and forward, when the first page has code", "open shop", "look", "go basket", "look", "go search", "look", "back", "look", "back", "look", "forward", "look"),
	way("an address that is new, for code that was there before the last page", "go shop", "look", "press apple", "go basket", "look", "press remove", "look", "go shop2", "look", "press pear", "look", "go basket", "look"),
	way("the same page for somebody else", "go shop", "look", "press apple", "go shop2", "look", "press pear", "look", "go shop", "look", "back", "look"),
	way("a note is stored a moment after the last letter", "go notes", "look", "type note milk", "wait 700", "look", "go plain", "look", "go notes", "look"),
	way("a note is stored when somebody leaves at once", "go notes", "look", "type note tea", "go plain", "look", "go notes", "look", "back", "look", "back", "look"),
	way("an answer comes when somebody is somewhere else", "go search", "look", "enter q milk", "go shop", "look", "wait 300", "look", "go search", "look", "enter q tea", "wait 300", "look"),
	way("an answer comes after the same page has opened again", "go search", "look", "enter q milk", "go search", "look", "wait 300", "look"),
	way("a clock stops when somebody leaves", "go clock", "look", "wait 300", "go help", "look", "press ask", "wait 100", "look", "go clock", "look", "go plain", "look"),
	way("a clock goes on while the page before it is on its way", "go search", "look", "go clock", "reload", "look", "slow", "back", "look"),
	way("code that comes when it is needed, on the second visit", "go help", "look", "press ask", "wait 100", "look", "press ask", "look", "go plain", "look", "go help", "look", "press ask", "wait 100", "look"),
	way("a form that the server answers", "go shop", "look", "press apple", "go plain", "look", "enter name Ada", "look", "go basket", "look"),
	way("a page that is gone hears no keys", "go clock", "look", "key k", "wait 100", "look", "go notes", "look", "type note milk", "wait 700", "look"),
	way("a page that has stopped, and the next one", "go help", "look", "press wrong", "look", "go shop", "look", "press apple", "look", "go help", "look", "press ask", "wait 100", "look"),
	way("the page before its code is there: a button", "hold", "go shop", "there", "press apple", "release", "look", "press apple", "look"),
	way("the page before its code is there: a form", "hold", "go search", "there", "enter q milk", "release", "wait 300", "look"),
	way("the page before its code is there: a text", "hold", "go notes", "there", "type note milk", "release", "wait 700", "look"),
	way("somebody goes on before the code is there", "go plain", "look", "hold", "go shop", "there", "go basket", "there", "release", "look", "press remove", "look", "go shop", "look", "press pear", "look"),
	way("somebody goes on before the code is there, to a page without any", "hold", "go shop", "there", "go plain", "there", "release", "look", "go shop", "look", "press apple", "look"),
	way("somebody goes back before the code is there", "go shop", "look", "press apple", "hold", "go notes", "there", "back", "there", "release", "look", "press pear", "look"),
	way("somebody presses something, and goes on before the code is there", "hold", "go shop", "there", "press apple", "go basket", "there", "press remove", "release", "look", "go shop", "look"),
	way("right after Back, somebody presses a link", "go shop", "look", "go basket", "look", "slow", "hurry go notes", "look"),
	way("right after Back, somebody goes back once more", "go shop", "look", "go basket", "look", "slow", "hurry back", "look"),
	way("right after Back, somebody presses a button", "go shop", "look", "go basket", "look", "slow", "hurry press apple", "wait 300", "look"),
	way("right after Back, somebody types", "go notes", "look", "go basket", "look", "slow", "hurry type note milk", "wait 700", "look"),
	way("what was typed is there after Back", "go search", "look", "type q milk", "look", "go shop", "look", "back", "look"),
	way("what was typed before the code was there, after Back", "hold", "go search", "there", "type q tea", "go plain", "there", "release", "wait 300", "back", "look"),
];

const buttons = { shop: ["press apple", "press pear"], shop2: ["press apple", "press pear"], basket: ["press remove"], notes: ["type note a", "type note bc"], search: ["enter q milk", "type q tea"], clock: ["wait 200", "key k"], help: ["press ask", "press ask", "press wrong"], plain: ["enter name Ada", "type name Bob"], ordered: ["type name Bob"] };
const pages = Object.keys(buttons).filter((name) => name != "ordered");

/** A random way. The same seed gives the same one. */
export const random = (seed) => {
	let state = Math.imul(seed, 2654435761) + 1;
	const one = (list) => {
		state = (Math.imul(state ^ (state >>> 15), 2246822519) + 1) | 0;
		const x = Math.imul(state ^ (state >>> 13), 3266489917);
		return list[((x ^ (x >>> 16)) >>> 0) % list.length];
	};
	const steps = [];
	const history = ["plain"];
	let at = 0;
	const code = new Set(); // that was there before
	const goes = (page) => (history.splice(++at), history.push(page), code.add(page.slice(0, 4)));
	// Browsers and libraries differ in what they do with a link to the same address.
	const other = () => one(pages.filter((page) => page != history[at]));
	for (let i = 0; i < 12; i++) {
		const page = history[at];
		const what = one(["go", "go", "go", "press", "press", "press", "back", "forward", "hasty"]);
		if (what == "back" && at > 0) at--, steps.push("back", "look");
		else if (what == "forward" && at < history.length - 1) at++, steps.push("forward", "look");
		else if (what == "press") {
			const step = one(buttons[page]);
			steps.push(step);
			if (step == "enter name Ada") goes("ordered");
			if (one([true, true, false]) || step.startsWith("enter")) steps.push("wait 500", "look");
		} else {
			// Whoever is in a hurry goes on before the code of a page is there.
			if (what == "hasty") {
				const between = other();
				const here = code.has(between.slice(0, 4));
				goes(between);
				steps.push("hold", "go " + between, "there");
				// Code that was in this document before is there already. A browser that loads the page asks for it.
				if (one([true, false])) steps.push(...[one(buttons[between].filter((x) => x != "enter name Ada"))].filter(() => !here));
			}
			const next = other();
			goes(next);
			steps.push("go " + next);
			if (what == "hasty") steps.push("there", "release");
			steps.push("look");
		}
	}
	return way("random way " + seed, ...steps);
};
