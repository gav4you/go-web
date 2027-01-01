// Does the work of a test in several browsers at once. Most of its time goes into waiting, so that saves a lot.
import { fork } from "node:child_process";
import { Missing, noAnswer } from "./chrome.mjs";

const helper = process.env.LAB_HELPER == "1";

/**
 * Gives an answer to each item of a list, in the order of the list, and the name of the browser. It starts this
 * program several times, and each copy takes the next item when it is ready. start runs in every copy, before
 * the first item, and returns the browser's name, answer(item), and close(). The items and the answers are data
 * that JSON can hold.
 */
export const share = async (list, copies, start) => {
	if (helper) return help(start);
	const answers = [];
	let next = 0, name;
	const one = () =>
		new Promise((done, fail) => {
			const child = fork(process.argv[1], process.argv.slice(2), { env: { ...process.env, LAB_HELPER: "1" } });
			process.on("exit", () => child.kill());
			child.on("message", (m) => {
				if (m.missing) return fail(new Missing(m.missing));
				if ("name" in m) name = m.name;
				else answers[m.i] = m.answer;
				if (next < list.length) child.send({ i: next, item: list[next++] });
				else child.send({ end: true });
			});
			child.on("error", fail);
			child.on("exit", (code) => (code ? fail(Error("a copy of this program ended with " + code)) : done()));
		});
	await Promise.all(Array.from({ length: Math.min(copies, list.length) }, one));
	return { name, answers };
};

const help = async (start) => {
	const messages = [];
	let wake = () => {};
	process.on("message", (m) => (messages.push(m), wake()));
	// The first program is gone, or wants this one to end. The browser has to end with it.
	process.on("disconnect", () => process.exit(1));
	process.on("SIGTERM", () => process.exit(1));
	let work;
	try {
		work = await start();
	} catch (e) {
		if (!(e instanceof Missing)) throw e;
		process.send({ missing: e.message }, () => process.exit(0));
		return new Promise(() => {});
	}
	process.send({ name: work.name });
	for (;;) {
		while (!messages.length) await new Promise((yes) => (wake = yes));
		const { i, item, end } = messages.shift();
		if (end) break;
		const late = setTimeout(() => (console.error(`${work.name} gave no answer for 3 minutes: ${JSON.stringify(item)}`), process.exit(noAnswer)), 180000);
		process.send({ i, answer: await work.answer(item) });
		clearTimeout(late);
	}
	await work.close();
	process.exit(0);
};
