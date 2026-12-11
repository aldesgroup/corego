package core

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// ------------------------------------------------------------------------------------------------
// Case-changing functions
// ------------------------------------------------------------------------------------------------

// pascalToSeparated converts a PascalCase string to seperated case like kebab-case or snake_case
func pascalToSeparated(s string, sep rune) string {
	if s == "" {
		return s
	}

	var buffer bytes.Buffer

	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 && i+1 < len(s) && (unicode.IsLower(rune(s[i+1])) || unicode.IsLower(rune(s[i-1]))) {
				buffer.WriteRune(sep)
			}
			buffer.WriteRune(unicode.ToLower(r))
		} else if unicode.IsDigit(r) && i > 0 && unicode.IsLetter(rune(s[i-1])) && !digitsContinueWord(s[i:]) {
			buffer.WriteRune(sep)
			buffer.WriteRune(r)
		} else {
			buffer.WriteRune(r)
		}
	}

	return buffer.String()
}

// digitsContinueWord tells whether the leading run of digits in s is directly followed by a lowercase letter,
// meaning the digits are part of a word (e.g. "b2b") rather than a standalone number (e.g. "Branch1Type")
func digitsContinueWord(s string) bool {
	rest := strings.TrimLeftFunc(s, unicode.IsDigit)

	return rest != "" && unicode.IsLower([]rune(rest)[0])
}

// PascalToNatural converts a PascalCase string to pascal case
func PascalToNatural(s string) string {
	return pascalToSeparated(s, ' ')
}

// PascalToKebab converts a PascalCase string to kebab-case.
func PascalToKebab(s string) string {
	return pascalToSeparated(s, '-')
}

// PascalToSnake converts a PascalCase string to snake_case.
func PascalToSnake(s string) string {
	return pascalToSeparated(s, '_')
}

// separatedToPascal converts a separated case string to PascalCase
func separatedToPascal(s string, sep string) string {
	words := []string{}

	for _, word := range strings.Split(s, sep) {
		if len(word) > 0 {
			// Capitalize the first letter of each word manually.
			words = append(words, strings.ToUpper(word[:1])+word[1:])
		}
	}

	return strings.Join(words, "")
}

// KebabToPascal converts a kebab-case string to PascalCase
func KebabToPascal(s string) string {
	return separatedToPascal(s, "-")
}

// SnakeToPascal converts a snake_case string to PascalCase
func SnakeToPascal(s string) string {
	return separatedToPascal(s, "_")
}

// SnakeToCamel converts a snake_case string to camelCase
func SnakeToCamel(s string) string {
	return PascalToCamel(SnakeToPascal(s))
}

// PascalToCamel converts a PascalCase string to camelCase.
// Acronyms are title-cased: DeviceID → deviceId, URLParser → urlParser.
func PascalToCamel(s string) string {
	runes := []rune(s)
	size := len(runes)

	if size == 0 || unicode.IsLower(runes[0]) {
		return s
	}

	// Split into words at each uppercase letter that starts a new word:
	// - lowercase→uppercase transition (e.g. "Device|Name")
	// - uppercase+uppercase→lowercase transition (e.g. "URL|Parser", "Device|ID|s")
	var words [][]rune
	start := 0
	for i := 1; i < size; i++ {
		if unicode.IsUpper(runes[i]) {
			if unicode.IsLower(runes[i-1]) || (i+1 < size && unicode.IsLower(runes[i+1]) && unicode.IsUpper(runes[i-1])) || unicode.IsDigit(runes[i-1]) {
				words = append(words, runes[start:i])
				start = i
			}
		}
	}
	words = append(words, runes[start:])

	// First word: all lowercase; subsequent words: title case (first upper, rest lower).
	var result []rune
	for j, w := range words {
		for k, r := range w {
			if j == 0 || k > 0 {
				result = append(result, unicode.ToLower(r))
			} else {
				result = append(result, unicode.ToUpper(r))
			}
		}
	}

	return string(result)
}

// ToPascal converts string to PascalCase
func ToPascal(s string) string {
	if s == "" {
		return s
	}

	return string(unicode.ToUpper(rune(s[0]))) + s[1:]
}

// ----------------------------------------------------------------------------
// Misc
// ----------------------------------------------------------------------------

// ToAcronym converts "ThisPascalName" to "TPN"
func ToAcronym(input string) string {
	var result []rune

	for _, r := range input {
		if unicode.IsUpper(r) {
			result = append(result, r)
		}
	}

	return string(result)
}

const charSet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// RandomString generates a random string of the given length
func RandomString(length int) string {
	// Create a slice to store the characters of the random string
	randomString := make([]byte, length)

	// Populate the slice with random characters
	for i := 0; i < length; i++ {
		randomString[i] = charSet[rand.Intn(len(charSet))]
	}

	// Convert the slice to a string and return
	return string(randomString)
}

func PascalToShort(pascalCasedString string) (result string) {
	for _, bit := range strings.Split(pascalToSeparated(pascalCasedString, '.'), ".") {
		bit = ToPascal(strings.ToLower(bit))
		if len(bit) > 3 {
			bit = bit[:3]
		}
		result += bit
	}

	return
}

// ----------------------------------------------------------------------------
// Substrings / trimming
// ----------------------------------------------------------------------------

// Getting in the given content the part before the given separator
func Before(content string, sep string) string {
	before, _, _ := strings.Cut(content, sep)
	return before
}

// Getting in the given content the part after the given separator
func After(content string, sep string) string {
	_, after, _ := strings.Cut(content, sep)
	return after
}

// Remove from the content all occurrences of the given substrings
func Clean(content string, rem ...string) string {
	for _, r := range rem {
		content = strings.ReplaceAll(content, r, "")
	}
	return content
}

// ----------------------------------------------------------------------------
// Padding strings
// ----------------------------------------------------------------------------

const eludedSuffix = " (...)"
const eludedSuffixLen = len(eludedSuffix)

// Elude returns the given content, but eludes it with "..." if it is longer than the given maxLength
func Elude(content string, maxLength int) string {
	if len(content) <= maxLength-eludedSuffixLen {
		return content
	}

	return content[:maxLength-eludedSuffixLen] + eludedSuffix
}

// PadRight pads the given string with spaces on the right to reach the specified width
func PadRight(s string, width int, with string) string {
	if len(s) >= width {
		return s
	}

	return s + strings.Repeat(with, width-len(s))
}

// PadLeft pads the given string with spaces on the left to reach the specified width
func PadLeft(s string, width int, with string) string {
	if len(s) >= width {
		return s
	}

	return strings.Repeat(with, width-len(s)) + s
}

// ----------------------------------------------------------------------------
// Converting strings
// ----------------------------------------------------------------------------

// function that takes a slice of string-derived values and converts them to a slice of strings
func ToStrings[STRTYP ~string](values []STRTYP) []string {
	result := make([]string, len(values))
	for i, v := range values {
		result[i] = string(v)
	}
	return result
}

//------------------------------------------------------------------------------
// Normalization functions
//------------------------------------------------------------------------------

// IStringNormalizer defines the functions our string normalizer should expose
type IStringNormalizer interface {
	// basic normalization function: "Yoùr Śtring šđčćžŠĐČĆŽ Ötzi's Nationalität èàì" => "Your String sđcczSĐCCZ Otzi's Nationalitat eai"
	String(str string) (result string, err error)
	// normalizes and capitalizes: Jean-Vincent Placé => JEAN-VINCENT PLACE
	ToUpper(str string) (result string, err error)
}

// will implement IStringNormalizer
type stringNormalizer struct {
	transformer transform.Transformer
}

// String : IStringNormalizer implementation
func (thisNormalizer *stringNormalizer) String(str string) (result string, err error) {
	result, _, err = transform.String(thisNormalizer.transformer, str)

	return result, err
}

// ToUpper : IStringNormalizer implementation
func (thisNormalizer *stringNormalizer) ToUpper(str string) (result string, err error) {
	result, err = thisNormalizer.String(str)
	if err != nil {
		return str, err
	}

	return strings.ToUpper(result), nil
}

// normalizerPool holds reusable normalizers: a normalizer is stateful, so it must never be shared
// between goroutines at the same time, but it can be reused sequentially
var normalizerPool = sync.Pool{
	New: func() any {
		return &stringNormalizer{
			transformer: transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC),
		}
	},
}

// AcquireStringNormalizer pulls a string normalizer from a pool, along with the function releasing it back to the pool.
// Use it to normalize several strings with the same normalizer:
//
//	normalizer, release := AcquireStringNormalizer()
//	defer release()
//
// The normalizer is NOT thread-safe, and must not be used anymore once released.
func AcquireStringNormalizer() (normalizer IStringNormalizer, release func()) {
	pooled := normalizerPool.Get().(*stringNormalizer)
	var once sync.Once

	return pooled, func() { once.Do(func() { normalizerPool.Put(pooled) }) }
}

// WithStringNormalizer runs the given function with a pooled normalizer, released when the function returns.
func WithStringNormalizer(fn func(normalizer IStringNormalizer)) {
	normalizer, release := AcquireStringNormalizer()
	defer release()

	fn(normalizer)
}

// NormalizeStringOnce removes accents from a given string, using a pooled normalizer.
// Example: "Yoùr Śtring šđčćžŠĐČĆŽ Ötzi's Nationalität èàì" => "Your String sđcczSĐCCZ Otzi's Nationalitat eai"
// For multiple successive calls, it is recommended to use AcquireStringNormalizer and call String on the same normalizer.
func NormalizeStringOnce(str string) (result string, err error) {
	normalizer, release := AcquireStringNormalizer()
	defer release()

	return normalizer.String(str)
}

// NormalizeAndCapOnce normalizes and upper caps a given string, using a pooled normalizer. I.e. Jean-Vincent Placé => JEAN-VINCENT PLACE
// For multiple successive calls, it is recommended to use AcquireStringNormalizer and call ToUpper on the same normalizer.
func NormalizeAndCapOnce(str string) (result string, err error) {
	normalizer, release := AcquireStringNormalizer()
	defer release()

	return normalizer.ToUpper(str)
}

// ------------------------------------------------------------------------------------------------
// Some printing utils, for debugging purposes mainly
// ------------------------------------------------------------------------------------------------

func MustJson(obj any) string {
	bytes, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(bytes)
}
