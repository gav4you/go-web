// Package answers is only needed by those who ask.
package answers

import (
	"strconv"
	"strings"

	"PLATFORM/web"
)

type State struct{ Asked int }

var all = []string{
	"The shop opens at nine in the morning and closes at six, and on Saturdays it closes at one.",
	"Whoever isn't happy with something can bring it back for thirty days, also without the box that it came in.",
	"We send things to every address in the country, and it takes two days, or three before a holiday.",
	"Apples come from the farm behind the river, and we pick them up there each Tuesday and Friday before sunrise.",
	"Pears need a cool and dark place, and they shouldn't lie next to bananas, because those let them ripen too quickly.",
	"A basket stays in your browser until you order, and nobody else can see what you have put into it.",
	"You pay when the box arrives, with money, with a card or with your phone, whichever you like best.",
	"If nobody is at home, the driver asks a neighbour, writes that on a green note, and leaves it at your door.",
	"Children can visit the farm in summer, feed the goats, and take home whatever they find under the trees.",
	"For a wedding or a large party, please call a week before, so that we can ask three more farms for help.",
	"We don't sell anything that was flown in, and that's why there are no mangoes, lychees or pineapples here.",
	"Boxes are made of paper from old boxes. Please give them back to the driver, who brings them to the mill.",
	"The prices change on Mondays. What you have ordered before keeps the price that you saw at that time.",
	"Our honey is from two hives on the roof. In a cold spring there isn't any, and then we would rather say so.",
	"Whoever works here gets the same wage for the same work, and everybody can read the list in the kitchen.",
	"The oldest tree is a hundred and forty years old. Its apples are small, sour, and wonderful for a cake.",
	"Dogs may wait at the entrance, where there is water, a blanket, and mostly somebody who wants to pet them.",
	"If you find a worm in an apple, congratulations, nobody has sprayed it. You get another one all the same.",
}

func Give(s *State, b *web.Browser, e web.Event) {
	words := strings.Fields(all[s.Asked%len(all)])
	s.Asked++
	b.SetText("answer", "Answer "+strconv.Itoa(s.Asked)+" has "+strconv.Itoa(len(words))+" words: "+strings.Join(words, " "))
}
