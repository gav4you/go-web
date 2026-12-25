// Pages of browsers that Playwright can't drive. They have the few functions of
// Playwright's pages that the checks use, and only need a way to run a script in
// the page. The rest differs from browser to browser: opening an address, and
// what a hand does.
import { sleep } from "./server.mjs";

/** Says why a check can't run in this browser. */
export class NotHere extends Error {}

export class Page {
	constructor(context) {
		this.context = () => context;
		this.keyboard = { press: (key) => this.press(key) };
	}
	on() {}
	async waitForFunction(f, arg, { timeout = 15000 } = {}) {
		for (const end = performance.now() + timeout; ; await sleep(40)) {
			const value = await this.evaluate(f, arg).catch((e) => {
				if (!/null|undefined|the page was left/.test(e.message)) throw e; // the page is still loading
			});
			if (value) return value;
			if (performance.now() > end) throw Error("Timeout");
		}
	}
	waitForURL(pattern, { waitUntil } = {}) {
		const there = ([pattern, whole]) => RegExp(pattern).test(location.href) && (!whole || document.readyState == "complete");
		return this.waitForFunction(there, [pattern.source, waitUntil != "commit"]);
	}
	focus(selector) {
		return this.evaluate((selector) => document.querySelector(selector).focus(), selector);
	}
	set(selector, value, events) {
		return this.evaluate(
			([selector, value, events]) => {
				const e = document.querySelector(selector);
				e.focus();
				e.value = value;
				for (const name of events) e.dispatchEvent(new CustomEvent(name, { bubbles: true }));
			},
			[selector, value, events],
		);
	}
	/** Writes in place of everything in a field, as someone does. If only a script
	 * did it, the browser wouldn't tell afterwards that the field has changed. */
	fill(selector, value) {
		return this.evaluate(
			([selector, value]) => {
				const e = document.querySelector(selector);
				e.focus();
				e.select?.();
				document.execCommand(value ? "insertText" : "delete", false, value);
				if (e.value == value) return;
				e.value = value; // a date, for example
				e.dispatchEvent(new CustomEvent("input", { bubbles: true }));
			},
			[selector, value],
		);
	}
	selectOption(selector, value) {
		return this.set(selector, value, ["input", "change"]);
	}
	property(selector, name) {
		return this.evaluate(([selector, name]) => document.querySelector(selector)[name], [selector, name]);
	}
	inputValue(selector) {
		return this.property(selector, "value");
	}
	isChecked(selector) {
		return this.property(selector, "checked");
	}
	isDisabled(selector) {
		return this.property(selector, "disabled");
	}
	getAttribute(selector, name) {
		return this.evaluate(([selector, name]) => document.querySelector(selector).getAttribute(name), [selector, name]);
	}
	locator(selector) {
		const visible = (selector) => document.querySelector(selector).getClientRects().length > 0;
		return {
			textContent: () => this.property(selector, "textContent"),
			getAttribute: (name) => this.getAttribute(selector, name),
			isVisible: () => this.evaluate(visible, selector),
			waitFor: () => this.waitForFunction(visible, selector),
			pressSequentially: (text) => this.type(selector, text),
		};
	}
}
