// Package tagged has a type that go vet refuses, so it can't stand in the test.
package tagged

type Data struct {
	Name string
	note string `json:"note"`
}

func New(note string) Data { return Data{note: note} }

func (d Data) Note() string { return d.note }
