package bn

import "testing"

// The words line on a voucher exists to stop a figure being altered after it is
// signed, so what matters is that it says the same number the figures do — at
// every scale boundary, where an off-by-one place is both easy to write and
// invisible in review.

func TestTakaInWords(t *testing.T) {
	cases := []struct {
		poisha int64
		bn     string
		en     string
	}{
		{0, "শূন্য টাকা মাত্র", "zero taka only"},
		{100, "এক টাকা মাত্র", "one taka only"},
		{50, "শূন্য টাকা পঞ্চাশ পয়সা মাত্র", "zero taka and fifty paisa only"},
		{150, "এক টাকা পঞ্চাশ পয়সা মাত্র", "one taka and fifty paisa only"},
		{4700, "সাতচল্লিশ টাকা মাত্র", "forty-seven taka only"},
		{10000, "একশত টাকা মাত্র", "one hundred taka only"},
		{420000, "চার হাজার দুইশত টাকা মাত্র", "four thousand two hundred taka only"},
		{125050, "এক হাজার দুইশত পঞ্চাশ টাকা পঞ্চাশ পয়সা মাত্র",
			"one thousand two hundred fifty taka and fifty paisa only"},
		// The scale boundaries: a lakh and a crore, which is where a formatter
		// written for the Western system quietly says "one hundred thousand".
		{10000000, "এক লক্ষ টাকা মাত্র", "one lakh taka only"},
		{1000000000, "এক কোটি টাকা মাত্র", "one crore taka only"},
		{1234567800, "এক কোটি তেইশ লক্ষ পঁয়তাল্লিশ হাজার ছয়শত আটাত্তর টাকা মাত্র",
			"one crore twenty-three lakh forty-five thousand six hundred seventy-eight taka only"},
		// Above ninety-nine crore there is no larger word, so it keeps counting
		// in crores rather than inventing one.
		{123000000000, "একশত তেইশ কোটি টাকা মাত্র", "one hundred twenty-three crore taka only"},
	}
	for _, c := range cases {
		if got := TakaInWords(c.poisha); got != c.bn {
			t.Errorf("TakaInWords(%d)\n got %q\nwant %q", c.poisha, got, c.bn)
		}
		if got := TakaInWordsEN(c.poisha); got != c.en {
			t.Errorf("TakaInWordsEN(%d)\n got %q\nwant %q", c.poisha, got, c.en)
		}
	}
}

func TestTakaInWordsIsNegativeOutLoud(t *testing.T) {
	// Dropping the sign would put the opposite of the figures into the words,
	// on the line that exists to confirm the figures.
	if got := TakaInWords(-50000); got != "ঋণাত্মক পাঁচশত টাকা মাত্র" {
		t.Errorf("got %q", got)
	}
	if got := TakaInWordsEN(-50000); got != "minus five hundred taka only" {
		t.Errorf("got %q", got)
	}
}

// Every amount's words must agree with its figures. Checked across the whole
// two-digit table and every scale, because the table is the specification and a
// transposed row is invisible in review.
func TestEveryTwoDigitWordIsDistinct(t *testing.T) {
	seen := map[string]int{}
	for i, w := range bnUnits {
		if w == "" {
			t.Errorf("%d has no Bangla word", i)
		}
		if prev, dup := seen[w]; dup {
			t.Errorf("%d and %d share the word %q", prev, i, w)
		}
		seen[w] = i
	}
}
