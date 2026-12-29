// Runs the pages of this website in this browser.
import { all } from "./all.js";

const json = async (file) => (await fetch(file)).json();
const tell = (text) => (document.getElementById("told").textContent = text);

const began = performance.now();
all(json, (file) => import(file), tell).then(
	(answer) => {
		for (const text of answer.differences) document.getElementById("differences").append(Object.assign(document.createElement("li"), { textContent: text }));
		globalThis.random = { ...answer, seconds: Math.round((performance.now() - began) / 100) / 10 };
	},
	(e) => {
		tell("This page doesn't work: " + e);
		globalThis.random = { differences: [String(e)] };
	},
);
