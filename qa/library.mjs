/** What old libraries do to the browser's own functions, as far as other scripts
 * on the same page notice it. Many websites still have one of them. */
export const library = () => {
	// Prototype, and MooTools from 1.3 to 1.5: there is no second argument.
	Array.from = (x) => (x == null ? [] : Array.prototype.slice.call(x));
	// MooTools up to 1.5
	globalThis.Event = function (e) {
		this.event = e;
	};
	// Prototype fails for an element without a place.
	HTMLElement.prototype.remove = function () {
		this.parentNode.removeChild(this);
		return this;
	};
	// Prototype 1.6
	Array.prototype.reduce = function () {
		return this.length > 1 ? this : this[0];
	};
	Array.prototype.toJSON = function () {
		return "[" + this.map((x) => JSON.stringify(x)).join(", ") + "]";
	};
};
