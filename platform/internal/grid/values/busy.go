package values

// Near has whole numbers next to those that page code asks for before it does a whole formula at once,
// and next to those where a float64 or an int64 ends. NearUnsigned has the same bits.
var (
	Near         = near()
	NearUnsigned = func() (list []uint64) {
		for _, n := range Near {
			list = append(list, uint64(n))
		}
		return list
	}()
)

// Far has indexes in and next to a list with five elements, and far away from it.
var Far = []int{-1 << 63, -1 << 40, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 1 << 31, 1<<53 - 1, 1 << 53, 1<<63 - 1}

func near() []int {
	list := []int{0, 1, -1, 2, 3, 7, -8, 255, 1 << 31, 1<<32 + 5, 1 << 62, -1 << 62, 1<<63 - 1, -1 << 63}
	for n := 1000000; n <= 1000000000000000; n *= 10 {
		for _, by := range []int{1, 2, 5} {
			list = append(list, n/10*by, n/10*by+1, -(n / 10 * by), -(n/10*by)-1)
		}
	}
	for n := 1 << 26; n <= 1<<55; n *= 8 {
		list = append(list, n-1, n, n+1, -n)
	}
	return append(list, 1<<53-1, 1<<53, 1<<53+1, -(1<<53 - 1), -1<<53, -1<<53-1, 94906265, 94906267)
}

// HalvesOf and Twist change a number with 32 bits, and Doubled any whole number.
func HalvesOf(n uint32) (uint32, uint32) { return n >> 16, n<<16 | 1 }
func Twist(n uint32) uint32              { return n*0x9e3779b1 ^ n>>15 }
func Doubled(n int) int                  { return n * 2 }
