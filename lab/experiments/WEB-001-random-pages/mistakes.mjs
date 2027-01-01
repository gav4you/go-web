// Lists small mistakes that somebody could make in the JavaScript that Go Web adds to its pages. Node.js
// brings the parser: run it with --expose-internals.
//
//	node --expose-internals mistakes.mjs PIECES.json
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { parse } = require("internal/deps/acorn/acorn/dist/acorn");
const { full } = require("internal/deps/acorn/acorn-walk/dist/walk");

const others = { "==": "!=", "!=": "==", "===": "!==", "!==": "===", "<": "<=", "<=": "<", ">": ">=", ">=": ">", "+": "-", "-": "+", "*": "/", "/": "*", "&&": "||", "||": "&&" };
const isText = (n) => (n.type == "Literal" && typeof n.value == "string") || n.type == "TemplateLiteral" || (n.type == "BinaryExpression" && n.operator == "+" && (isText(n.left) || isText(n.right)));

const mistakes = (name, code) => {
	const list = new Map();
	const text = (n) => code.slice(n.start, n.end);
	const add = (from, to, now, Kind, was = code.slice(from, to), then = now) => {
		const Piece = code.slice(0, from) + now + code.slice(to);
		if (Piece != code && !list.has(Piece)) list.set(Piece, { Place: name, Was: was, Now: then, Kind, Piece });
	};
	const put = (n, now, kind) => add(n.start, n.end, now, kind);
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
				const at = code.indexOf(n.operator, n.left.end);
				add(at, at + n.operator.length, now, "sign exchanged", text(n), text(n.left) + now + text(n.right));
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
	return [...list.values()];
};

const pieces = JSON.parse(readFileSync(process.argv[2], "utf8"));
console.log(JSON.stringify(Object.keys(pieces).sort().flatMap((name) => mistakes(name, pieces[name]))));
