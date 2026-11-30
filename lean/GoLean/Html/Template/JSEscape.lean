import GoLean.Strconv.PrintClassification
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Html.Template

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def jsSpecial (rune : Nat) : Bool :=
  rune == 92 || rune == 39 || rune == 34 || rune == 60 || rune == 62 ||
    rune == 38 || rune == 61 || rune < 32 || 128 ≤ rune

private def upperHex (n : Nat) : Nat :=
  if n < 10 then n + 48 else n + 55

private def upperHexDigits (width value : Nat) : List Nat :=
  (List.range width).reverse.map fun slot => upperHex (value / 16^slot % 16)

private def asciiWrites (byte : Nat) : List (List Nat) :=
  match byte with
  | 92 => [bytes "\\\\"]
  | 39 => [bytes "\\'"]
  | 34 => [bytes "\\\""]
  | 60 => [bytes "\\u003C"]
  | 62 => [bytes "\\u003E"]
  | 38 => [bytes "\\u0026"]
  | 61 => [bytes "\\u003D"]
  | value => [bytes "\\u00", [upperHex (value / 16)], [upperHex (value % 16)]]

private def jsWrites (pending : List Nat) : Nat → List Nat → List (List Nat)
  | 0, _ | _, [] => [pending.reverse]
  | fuel + 1, byte :: rest =>
    if !jsSpecial byte then
      jsWrites (byte :: pending) fuel rest
    else if byte < 128 then
      pending.reverse :: asciiWrites byte ++ jsWrites [] fuel rest
    else
      let input := byte :: rest
      let (rune, consumed) := GoLean.Unicode.Utf8.decodeRuneInString input
      let chunk := if GoLean.Strconv.PrintClassification.isPrint rune then input.take consumed
        else
          let width := if rune < 65536 then 4 else if rune < 1048576 then 5 else 6
          bytes "\\u" ++ upperHexDigits width rune
      pending.reverse :: chunk :: jsWrites [] fuel (input.drop consumed)

/-- Go 1.27.0 html/template/escape.go:992–994 forwards to
text/template/funcs.go:655–724. Results retain individual Write arguments. -/
def jsEscapeWrites (input : List Nat) : List (List Nat) :=
  jsWrites [] input.length input

/-- Go 1.27.0 html/template/escape.go:997–999 and
text/template/funcs.go:710–718. The allocation fast path is projected to bytes. -/
def jsEscapeString (input : List Nat) : List Nat :=
  if input.any jsSpecial then (jsEscapeWrites input).flatten else input

theorem jsEscapeWrites_null (tail : List Nat) :
    jsEscapeWrites (0 :: tail) = [] :: [92, 117, 48, 48] :: [48] :: [48] :: jsEscapeWrites tail := rfl

theorem jsEscapeString_clean (input : List Nat) (clean : input.any jsSpecial = false) :
    jsEscapeString input = input := by simp [jsEscapeString, clean]

end GoLean.Html.Template
