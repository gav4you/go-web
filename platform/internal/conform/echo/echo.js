// The browser adapter of package echo.
export default ({ fire, text }) => ({
	"echo.say": (e) => fire(e.ID, { Value: text(e.Text + e.Text) }),
});
