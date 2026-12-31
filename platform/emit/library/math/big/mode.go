//go:build goweb

package big

import "strconv"

// A RoundingMode says how a number is rounded that doesn't fit.
type RoundingMode byte

const (
	ToNearestEven RoundingMode = iota
	ToNearestAway
	ToZero
	AwayFromZero
	ToNegativeInf
	ToPositiveInf
)

func (i RoundingMode) String() string {
	if i > ToPositiveInf {
		return "RoundingMode(" + strconv.Itoa(int(i)) + ")"
	}
	return []string{"ToNearestEven", "ToNearestAway", "ToZero", "AwayFromZero", "ToNegativeInf", "ToPositiveInf"}[i]
}

// An Accuracy says whether a rounded number is smaller or larger than the exact one.
type Accuracy int8

const (
	Below Accuracy = -1
	Exact Accuracy = 0
	Above Accuracy = +1
)

func (i Accuracy) String() string {
	if i < Below || i > Above {
		return "Accuracy(" + strconv.Itoa(int(i)) + ")"
	}
	return []string{"Below", "Exact", "Above"}[i+1]
}
