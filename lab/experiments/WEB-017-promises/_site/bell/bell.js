// Rings a bell, and tells the page and the server of it.
export default ({ find, fire, leaving }) => {
	leaving.push(() => navigator.sendBeacon("bell"));
	return {
		ring: (e) => {
			find(e.ID).dataset.rung = "yes";
			fire("rung", {}); // no action of the page has this name
		},
	};
};
