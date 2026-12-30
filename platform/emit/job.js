// The part of a job that isn't translated from Go. A browser runs it beside the page, in a
// worker, which has no document. web.js starts it there, sends the input as a message, and
// gets a list for each thing that the job has to say. That begins with what it is, and then
// comes a text.
//
//	start           runs the start-up code of the Go packages
//	work            does the job, with its input and a function that hears texts meanwhile.
//	                It returns the result, or the text of an error, and which one it is
//
// "goweb:if" works as in web.js.
export default ({ start, work }) => {
	//goweb:if loose
	const text = (s) => (s.toWellFormed ? s.toWellFormed() : new TextDecoder("utf-8", { ignoreBOM: true }).decode(new TextEncoder().encode(s)));
	//goweb:end
	const say = (what, x, more) => {
		//goweb:if loose
		x = text(x);
		//goweb:end
		postMessage([what, x, more]);
	};
	const run = (f) => {
		try {
			f();
		} catch (e) {
			//goweb:if throws
			e.say?.();
			for (let c = e; (c = c.cause); e.message += `, after: ${c.message}`) c.say?.();
			//goweb:end
			say("panic", e.message, e.stack);
		}
	};
	// The same code has run in the page when that opened, and has printed what it prints.
	const { log } = console;
	console.log = () => {};
	run(start);
	onmessage = ({ data }) => {
		console.log = log;
		let last;
		run(() => {
			const [x, ok] = work(data, (x) => x === last || say("part", (last = x)));
			say(ok ? "done" : "failed", x);
		});
	};
	say("up", "");
};
