// Package secrets is a page that brings passwords to its visitors, for TestSecrets.
package secrets

import (
	"github.com/gav4you/go-web/platform/internal/build/testdata/secrets/shop"
	"github.com/gav4you/go-web/platform/web"
)

// State is the state of the page.
type State struct{ Token string }

// Texts has a label and an id, which are no secrets.
var Texts = struct{ Password, NewPassword, ResetPassword string }{"Your password", "new-password", "/reset/it"}

// Page shows the name of the shop, and its settings come along.
var Page = web.Page[State]{Open: Open}

// Open shows everything.
func Open(s *State, b *web.Browser, start web.Start) {
	b.SetText("name", shop.Mine.Name)
	b.SetText("label", Texts.Password)
	b.SetText(Texts.NewPassword, Texts.ResetPassword)
	keys := map[string]string{}
	keys["region"] = "eu-west-1"
	keys["api_key"] = "k-123456789"
	b.SetText("count", keys[start.Data])
	b.SetText("token", shop.BotToken)
}
