// Package shop has the settings of a shop.
package shop

// Settings are what a server knows.
type Settings struct {
	Name, Password string
}

// Mine is this shop.
var Mine = Settings{
	Name: "Lamps",
	// Nobody on the page asks for this.
	Password: "swordfish",
}

const BotToken = "123:abcdef"

// Other isn't used by the page, so its password stays on the server.
var Other = Settings{"Chairs", "not on the page"}

// Third neither.
var Third = Settings{Name: "Tables", Password: "stays-here"}
