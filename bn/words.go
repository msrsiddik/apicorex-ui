package bn

import "strings"

// Amounts written out in words, for the line every printed voucher, receipt and
// payslip carries under the figures.
//
// It is not decoration. On a paper voucher the figures are what a committee
// signs and the words are what stops a 4,200 becoming a 14,200 afterwards —
// which is the whole reason the line has been on Bangladeshi vouchers for as
// long as there have been vouchers.
//
// Both languages count in the South Asian system: hundred, thousand, lakh,
// crore. An English-language voucher printed in Bangladesh saying "four hundred
// and twenty thousand" would be arithmetically right and unreadable to the
// person checking it against ৪,২০,০০০.

// bnUnits are the Bangla words for 0–99.
//
// All hundred of them, because Bangla numerals are irregular the whole way up:
// ৪৭ is সাতচল্লিশ, not "চল্লিশ সাত". There is no rule to apply, so there is a
// table, and the table is the specification.
var bnUnits = [100]string{
	"শূন্য", "এক", "দুই", "তিন", "চার", "পাঁচ", "ছয়", "সাত", "আট", "নয়",
	"দশ", "এগারো", "বারো", "তেরো", "চৌদ্দ", "পনেরো", "ষোলো", "সতেরো", "আঠারো", "উনিশ",
	"বিশ", "একুশ", "বাইশ", "তেইশ", "চব্বিশ", "পঁচিশ", "ছাব্বিশ", "সাতাশ", "আটাশ", "ঊনত্রিশ",
	"ত্রিশ", "একত্রিশ", "বত্রিশ", "তেত্রিশ", "চৌত্রিশ", "পঁয়ত্রিশ", "ছত্রিশ", "সাঁইত্রিশ", "আটত্রিশ", "ঊনচল্লিশ",
	"চল্লিশ", "একচল্লিশ", "বিয়াল্লিশ", "তেতাল্লিশ", "চুয়াল্লিশ", "পঁয়তাল্লিশ", "ছেচল্লিশ", "সাতচল্লিশ", "আটচল্লিশ", "ঊনপঞ্চাশ",
	"পঞ্চাশ", "একান্ন", "বায়ান্ন", "তিপ্পান্ন", "চুয়ান্ন", "পঞ্চান্ন", "ছাপ্পান্ন", "সাতান্ন", "আটান্ন", "ঊনষাট",
	"ষাট", "একষট্টি", "বাষট্টি", "তেষট্টি", "চৌষট্টি", "পঁয়ষট্টি", "ছেষট্টি", "সাতষট্টি", "আটষট্টি", "ঊনসত্তর",
	"সত্তর", "একাত্তর", "বাহাত্তর", "তিয়াত্তর", "চুয়াত্তর", "পঁচাত্তর", "ছিয়াত্তর", "সাতাত্তর", "আটাত্তর", "ঊনআশি",
	"আশি", "একাশি", "বিরাশি", "তিরাশি", "চুরাশি", "পঁচাশি", "ছিয়াশি", "সাতাশি", "আটাশি", "ঊননব্বই",
	"নব্বই", "একানব্বই", "বিরানব্বই", "তিরানব্বই", "চুরানব্বই", "পঁচানব্বই", "ছিয়ানব্বই", "সাতানব্বই", "আটানব্বই", "নিরানব্বই",
}

var enUnits = [20]string{
	"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine",
	"ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen",
	"seventeen", "eighteen", "nineteen",
}

var enTens = [10]string{
	"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety",
}

// scale is one step of the South Asian system, largest first.
type scale struct {
	value int64
	bn    string
	en    string
}

var scales = []scale{
	{10000000, "কোটি", "crore"},
	{100000, "লক্ষ", "lakh"},
	{1000, "হাজার", "thousand"},
	{100, "শত", "hundred"},
}

// TakaInWords writes an amount out in Bangla: 420050 → "চার হাজার দুইশত টাকা
// পঞ্চাশ পয়সা মাত্র".
//
// "মাত্র" — only — closes the line, which is what makes it a statement of a
// total rather than the beginning of a longer number somebody could append to.
func TakaInWords(poisha int64) string {
	return takaInWords(poisha, false)
}

// TakaInWordsEN is the same amount in English, still counting in lakh and
// crore: "four thousand two hundred taka and fifty paisa only".
func TakaInWordsEN(poisha int64) string {
	return takaInWords(poisha, true)
}

func takaInWords(poisha int64, en bool) string {
	var b []string
	if poisha < 0 {
		// A negative amount on a voucher is not a thing anyone should be
		// printing, but silently dropping the sign would put the opposite of
		// the figures into the words, which is worse than saying so.
		b = append(b, pick(en, "ঋণাত্মক", "minus"))
		poisha = -poisha
	}
	taka, paisa := poisha/100, poisha%100

	b = append(b, numberInWords(taka, en), pick(en, "টাকা", "taka"))
	if paisa > 0 {
		b = append(b, pick(en, "", "and"), numberInWords(paisa, en), pick(en, "পয়সা", "paisa"))
	}
	b = append(b, pick(en, "মাত্র", "only"))

	out := strings.Join(b, " ")
	// pick returns "" for the Bangla side of "and", which leaves a double space.
	return strings.Join(strings.Fields(out), " ")
}

// numberInWords writes a whole number in the South Asian system.
//
// Zero is spelled rather than skipped: a voucher for no money is a mistake, and
// "শূন্য টাকা মাত্র" is how the paper says so.
func numberInWords(n int64, en bool) string {
	if n == 0 {
		return pick(en, bnUnits[0], enUnits[0])
	}
	var parts []string
	for _, s := range scales {
		if n < s.value {
			continue
		}
		count := n / s.value
		n %= s.value
		// The count of a scale is itself a number below 100 for every scale but
		// crore, where an amount above 99 crore keeps counting in crores —
		// there is no larger word in ordinary use.
		word := twoDigits(count, en, s.value == scales[0].value)
		if s.value == 100 && !en {
			// Bangla joins the hundred to its count — দুইশত, not দুই শত —
			// while হাজার, লক্ষ and কোটি stand as separate words. English
			// spaces all of them.
			parts = append(parts, word+s.bn)
			continue
		}
		parts = append(parts, word, pick(en, s.bn, s.en))
	}
	if n > 0 {
		parts = append(parts, twoDigits(n, en, false))
	}
	return strings.Join(parts, " ")
}

// twoDigits writes a number below 100, or recurses for a crore count that is
// larger than that.
func twoDigits(n int64, en, allowLarge bool) string {
	if allowLarge && n >= 100 {
		return numberInWords(n, en)
	}
	if !en {
		return bnUnits[n]
	}
	if n < 20 {
		return enUnits[n]
	}
	if n%10 == 0 {
		return enTens[n/10]
	}
	return enTens[n/10] + "-" + enUnits[n%10]
}

func pick(en bool, bnWord, enWord string) string {
	if en {
		return enWord
	}
	return bnWord
}
