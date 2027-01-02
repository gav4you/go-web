package odd

func last() any {
	type z int
	return Box[z]{}
}

type two[T any] struct{ a, b T }

func generic[T any](x T) any {
	type inner[X any] struct {
		T T
		X X
	}
	return two[inner[Node]]{a: inner[Node]{T: x}}
}

// Values returns one of each.
func Values() []any {
	type local struct{ N int }
	return []any{
		Box[Node]{Node{1}}, Box[*Node]{}, Box[[]Node]{}, Box[map[string][2]Node]{}, Box[func(Node, ...Node) (Node, error)]{},
		Box[any]{}, Box[error]{}, Box[byte]{}, Box[rune]{'x'}, Box[struct{}]{}, Box[Box[Node]]{},
		fields(), methods(), second(), several[string, Node](), several[int8, []local](), inside[string, Node](), inside[local, any](),
		list(1), list(Node{2}), Box[int]{3}.Literal(), Box[Node]{}.Literal(), Box[Node]{Node{4}}.Named(), hidden, last(),
		Box[local]{local{5}}, two[local]{}, generic("t"), generic(local{6}), &Box[Node]{}, []Box[Node]{{}}, struct{ L Box[Node] }{},
	}
}
