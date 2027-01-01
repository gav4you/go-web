// Lists small mistakes that somebody could make in a piece of JavaScript, each as
// [start, end, the text to put there, what kind of mistake it is]. Node.js brings the parser: run it
// with --expose-internals.
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { parse } = require("internal/deps/acorn/acorn/dist/acorn");
const { full } = require("internal/deps/acorn/acorn-walk/dist/walk");

const others = { "==": "!=", "!=": "==", "===": "!==", "!==": "===", "<": "<=", "<=": "<", ">": ">=", ">=": ">", "+": "-", "-": "+", "*": "/", "/": "*", "&&": "||", "||": "&&" };
const isText = (n) => (n.type == "Literal" && typeof n.value == "string") || n.type == "TemplateLiteral" || (n.type == "BinaryExpression" && n.operator == "+" && (isText(n.left) || isText(n.right)));

export const mistakes = (code) => {
	const list = [];
	const text = (n) => code.slice(n.start, n.end);
	const put = (n, now, kind) => list.push([n.start, n.end, now, kind]);
	full(parse(code, { ecmaVersion: "latest", sourceType: "module" }), (n) => {
		switch (n.type) {
			case "IfStatement":
				put(n.test, "true", "condition always true");
				put(n.test, "false", "condition never true");
				break;
			case "ConditionalExpression":
				put(n.test, `!(${text(n.test)})`, "condition turned round");
				break;
			case "LogicalExpression":
			case "BinaryExpression": {
				const now = others[n.operator];
				if (!now || (n.operator == "+" && (isText(n.left) || isText(n.right)))) break;
				const start = code.indexOf(n.operator, n.left.end);
				list.push([start, start + n.operator.length, now, "sign exchanged"]);
				break;
			}
			case "ExpressionStatement":
				if (n.expression.type != "Literal") put(n, ";", "step left out");
				break;
			case "ReturnStatement":
				if (n.argument) put(n, "return;", "nothing returned");
				break;
			case "UnaryExpression":
				if (n.operator == "!") put(n, text(n.argument), "not left out");
				break;
			case "Literal":
				if (typeof n.value == "number") put(n, String(n.value + 1), "number + 1");
				if (typeof n.value == "boolean") put(n, String(!n.value), "true and false exchanged");
		}
	});
	const seen = new Set();
	return list
		.filter((m) => code.slice(m[0], m[1]) != m[2] && !seen.has(m.join()) && seen.add(m.join()))
		.sort((a, b) => a[0] - b[0] || a[1] - b[1]);
};
