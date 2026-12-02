package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testInput string = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestParseInput(t *testing.T) {
	res, err := parseInput(testInput)
	if err != nil {
		t.Error(err)
	}

	inputLen := len(res)
	want := 21
	if inputLen != want {
		t.Errorf("wrong length; got: %d; want %d", inputLen, want)
	}
}

func TestSamplePartOne(t *testing.T) {
	res, err := PartOne(testInput)
	if err != nil {
		t.Error(err)
	}

	want := 186276
	assert.Equal(t, want, res, "wrong answer")
}

func TestSamplePartTwo(t *testing.T) {
	res, err := PartOne(testInput)
	if err != nil {
		t.Error(err)
	}

	want := 186276
	assert.Equal(t, want, res, "wrong answer")
}

func TestMostCommon(t *testing.T) {
	toReturn := 3

	ints, err := parseInput(testInput)
	require.NoError(t, err)

	res := mostCommon(ints, toReturn)

	assert.Equal(t, toReturn, len(res))
	assert.ElementsMatch(t, []int{76, 57, 43}, res)
}

func TestLeastCommon(t *testing.T) {
	toReturn := 3

	ints, err := parseInput(testInput)
	require.NoError(t, err)

	res := leastCommon(ints, toReturn)

	assert.Equal(t, toReturn, len(res))
	assert.ElementsMatch(t, []int{45, 78, 55}, res)
}
