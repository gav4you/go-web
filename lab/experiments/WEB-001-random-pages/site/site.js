// Runs the pages of this website in this browser, one after the other. Each of them has to do what it did before,
// when its answers were compared with those of Go.
import { run } from "./run.js";

const json = async (file) => (await fetch(file)).json();
const tell = (text) => (document.getElementById("told").textContent = text);

// Every engine has other words for its own mistakes, and Firefox has a kind of its own for calls without an end.
const kind = (why) => why.replace(/^JavaScript: (\w+)[^]*$/, (_, name) => "its own " + (name == "InternalError" ? "RangeError" : name));

/** Says where a page doesn't do what it should, or returns "". */
const compare = (should, does) => {
	const next = ({ Notes, Stopped }, at) => at < Notes.length ? JSON.stringify(Notes[at]) : Stopped ? "stops, " + Stopped : "is done";
	let at = 0;
	while (at < should.Notes.length && at < does.Notes.length && should.Notes[at] === does.Notes[at]) at++;
	if (at == should.Notes.length && at == does.Notes.length && kind(should.Stopped) == kind(does.Stopped)) return "";
	return `after ${at} notes it should say ${next(should, at)}, and says ${next(does, at)}`;
};

const all = async () => {
	const { pages, control } = await json("pages.json");
	const answer = { pages: pages.length, notes: 0, stops: 0, differences: [] };
	const titles = {};
	const differs = async (name) => {
		const [should, does] = await Promise.all([json(`pages/${name}.json`), run(() => import(`./pages/${name}.js`))]);
		if (should.Name) titles[name] = should.Name;
		answer.notes += does.Notes.length;
		answer.stops += does.Stopped != "";
		return compare(should, does);
	};
	for (const [i, name] of pages.entries()) {
		if (i % 20 == 0) tell(`Page ${i + 1} of ${pages.length} …`);
		const why = await differs(name);
		if (why) answer.differences.push(`${titles[name] ?? name}: ${why}`);
	}
	// What this one should say was changed, so it has to differ. It doesn't count as a page.
	const { notes, stops } = answer;
	if (!(await differs(control))) answer.differences.push("control: nobody would notice a wrong answer here");
	Object.assign(answer, { notes, stops });
	for (const text of answer.differences) document.getElementById("differences").append(Object.assign(document.createElement("li"), { textContent: text }));
	tell(answer.differences.length ? `${answer.differences.length} of ${pages.length} pages differ from Go in this browser:` : `All ${pages.length} pages give the answers of Go in this browser.`);
	return answer;
};

const began = performance.now();
all().then(
	(answer) => { globalThis.random = { ...answer, seconds: Math.round((performance.now() - began) / 100) / 10 }; },
	(e) => {
		tell("This page doesn't work: " + e);
		globalThis.random = { differences: [String(e)] };
	},
);
