import GoLean.Encoding.Json.ComposeOptions
import GoLean.Strconv.QuoteRune
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Encoding.Json.TextOptions

private def flag (index : Nat) (enabled : Bool) : Nat :=
  2^index + if enabled then 1 else 0

/- Go 1.27.0 encoding/json/jsontext/options.go:54–219 and
encoding/json/internal/jsonflags/flags.go:96–115. -/
def allowDuplicateNames := flag 1
def allowInvalidUTF8 := flag 2
def escapeForHTML := flag 9
def escapeForJS := flag 10
def preserveRawStrings := flag 5
def canonicalizeRawInts := flag 6
def canonicalizeRawFloats := flag 7
def reorderRawObjects := flag 8
def spaceAfterColon := flag 12
def spaceAfterComma := flag 13
def multiline := flag 11

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def quoteFirst (s : List Nat) : List Nat :=
  let (r, width) := GoLean.Unicode.Utf8.decodeRuneInString s
  if r == 65533 && width == 1 then
    [39,92,120] ++ GoLean.Strconv.QuoteRune.hexDigits 2 (s.head?.getD 0) ++ [39]
  else GoLean.Strconv.QuoteRune.quoteRune (Int.ofNat r)

private def whitespace (b : Nat) : Bool := b == 32 || b == 9

private def withSpace (s : List Nat) (suffix : String)
    (option : List Nat → ComposeOptions.Source) : Except (List Nat) ComposeOptions.Source :=
  let trimmed := s.dropWhile whitespace
  if trimmed.isEmpty then .ok (option s)
  else .error (ascii "json: invalid character " ++ quoteFirst trimmed ++ ascii suffix)

/-- Go 1.27.0 encoding/json/jsontext/options.go:232–253. Common indent
constants have the same observable bytes and option tag as validated values. -/
def withIndent (s : List Nat) : Except (List Nat) ComposeOptions.Source :=
  withSpace s " in indent" .indent

/-- Go 1.27.0 encoding/json/jsontext/options.go:265–270. -/
def withIndentPrefix (s : List Nat) : Except (List Nat) ComposeOptions.Source :=
  withSpace s " in indent prefix" .indentPrefix

theorem allowDuplicateNames_on : allowDuplicateNames true = 3 := rfl
theorem allowInvalidUTF8_on : allowInvalidUTF8 true = 5 := rfl
theorem escapeForHTML_on : escapeForHTML true = 513 := rfl
theorem escapeForJS_on : escapeForJS true = 1025 := rfl
theorem preserveRawStrings_on : preserveRawStrings true = 33 := rfl
theorem canonicalizeRawInts_on : canonicalizeRawInts true = 65 := rfl
theorem canonicalizeRawFloats_on : canonicalizeRawFloats true = 129 := rfl
theorem reorderRawObjects_on : reorderRawObjects true = 257 := rfl
theorem spaceAfterColon_on : spaceAfterColon true = 4097 := rfl
theorem spaceAfterComma_on : spaceAfterComma true = 8193 := rfl
theorem multiline_on : multiline true = 2049 := rfl

theorem withIndent_tab : withIndent [9] = .ok (.indent [9]) := rfl

theorem withIndentPrefix_invalid :
    withIndentPrefix [32, 0, 9] = .error (ascii "json: invalid character '\\x00' in indent prefix") := rfl

end GoLean.Encoding.Json.TextOptions
