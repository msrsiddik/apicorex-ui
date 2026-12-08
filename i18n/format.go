package i18n

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/msrsiddik/apicorex-ui/bn"
)

// Locale-aware number, money and date formatting.
//
// These delegate to ui/bn rather than reimplementing the rules, so a figure on
// screen and the same figure on a printed marksheet are formatted by one piece
// of code. A second formatter would drift, and the drift would show
// up as a receipt that disagrees with the screen it was printed from.

// N formats an integer in the request's locale: Bangla numerals under Bangla,
// Latin under English.
func N(ctx context.Context, n int) string {
	if FromContext(ctx).IsBangla() {
		return bn.BNInt(n)
	}
	return strconv.Itoa(n)
}

// N64 formats an int64 (a count, not money — see Money).
func N64(ctx context.Context, n int64) string {
	if FromContext(ctx).IsBangla() {
		return bn.BNInt(int(n))
	}
	return strconv.FormatInt(n, 10)
}

// Digits converts the ASCII digits inside an arbitrary string, leaving
// everything else alone. For values that are numeric but not numbers — an
// admission number like "2026-0457", a phone number.
func Digits(ctx context.Context, s string) string {
	if FromContext(ctx).IsBangla() {
		return bn.BN(s)
	}
	return s
}

// Money formats integer poisha as currency.
//
// Bangla gets the taka sign and South Asian digit grouping (৳ ১০,০০,০০০.০০ —
// last three digits, then pairs), which is what whoever reconciles the ledger
// expects. English keeps Latin digits but the same grouping: the grouping is a
// property of the region, not the script.
func Money(ctx context.Context, poisha int64) string {
	formatted := bn.Taka(poisha)
	if !FromContext(ctx).IsBangla() {
		// bn.Taka renders Bangla numerals; map them back for the English locale
		// rather than duplicating the grouping logic.
		formatted = latinDigits(formatted)
	}
	return glueTakaSign(formatted)
}

// glueTakaSign joins the taka sign to its digits with a no-break space.
//
// With an ordinary space a narrow cell or a wrapped sentence could break after
// the sign and leave "৳" at the end of one line with the figure on the next,
// which reads as a different, smaller number. This is the on-screen formatter;
// the PDF formatters (bn.Taka itself, pdf.Taka) keep the ordinary space, since
// a printed line is laid out by hand and a space that is not U+0020 is one more
// thing a PDF font has to carry.
func glueTakaSign(s string) string {
	return strings.Replace(s, "৳ ", "৳\u00a0", 1)
}

// MoneyInWords writes an amount out in words for the line a printed voucher,
// receipt or payslip carries under the figures.
//
// On paper the figures are what gets signed and the words are what stops a
// 4,200 becoming a 14,200 afterwards. Both languages count in lakh and crore:
// an English voucher printed in Bangladesh saying "four hundred and twenty
// thousand" is arithmetically right and unreadable to whoever checks it against
// ৪,২০,০০০.
func MoneyInWords(ctx context.Context, poisha int64) string {
	if FromContext(ctx).IsBangla() {
		return bn.TakaInWords(poisha)
	}
	return bn.TakaInWordsEN(poisha)
}

// Date formats a calendar date.
//
// Rendered in Asia/Dhaka, never UTC: a payment taken at 9pm Dhaka time must
// not display tomorrow's date.
func Date(ctx context.Context, t time.Time) string {
	if t.IsZero() {
		return ""
	}
	local := t.In(dhaka)
	if FromContext(ctx).IsBangla() {
		return bn.BNInt(local.Day()) + " " + bn.MonthBN(int(local.Month())) + " " + bn.BNInt(local.Year())
	}
	return local.Format("2 January 2006")
}

// MonthName returns a Gregorian month's name (1 = January) in the request's
// locale. Gregorian, not the Bengali calendar: school terms, fee months and
// exam schedules all run on the Gregorian year.
func MonthName(ctx context.Context, month int) string {
	if month < 1 || month > 12 {
		return ""
	}
	if FromContext(ctx).IsBangla() {
		return bn.MonthBN(month)
	}
	return time.Month(month).String()
}

// DateInput formats a date for an <input type="date">, which requires
// ISO 8601 with Latin digits regardless of the interface language.
func DateInput(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(dhaka).Format("2006-01-02")
}

// dhaka is the display timezone. Loaded once; falls back to a fixed +06:00 when
// the host has no zoneinfo database, which is common in a scratch container.
var dhaka = func() *time.Location {
	if loc, err := time.LoadLocation("Asia/Dhaka"); err == nil {
		return loc
	}
	return time.FixedZone("BST", 6*60*60)
}()

var banglaToLatin = map[rune]rune{
	'০': '0', '১': '1', '২': '2', '৩': '3', '৪': '4',
	'৫': '5', '৬': '6', '৭': '7', '৮': '8', '৯': '9',
}

func latinDigits(s string) string {
	out := []rune(s)
	for i, r := range out {
		if l, ok := banglaToLatin[r]; ok {
			out[i] = l
		}
	}
	return string(out)
}
