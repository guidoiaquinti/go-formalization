import GoLean.Strconv.PrintClassification
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Strconv.QuoteRune

open GoLean.Strconv.PrintClassification (isPrint isInGraphicList)
open GoLean.Unicode.Utf8 (appendRune validRune)

private def lowerHex (digit : Nat) : Nat :=
  if digit < 10 then digit + 48 else digit + 87

def hexDigits (width value : Nat) : List Nat :=
  (List.range width).reverse.map fun shift => lowerHex (value / 16^shift % 16)

private def namedEscape : Int → Option Nat
  | 7 => some 97
  | 8 => some 98
  | 12 => some 102
  | 10 => some 110
  | 13 => some 114
  | 9 => some 116
  | 11 => some 118
  | _ => none

private def escaped (rune : Int) (quote : Nat) (asciiOnly graphicOnly : Bool) : List Nat :=
  if rune == Int.ofNat quote || rune == 92 then
    [92, (rune % 256).toNat]
  else if asciiOnly && rune < 128 && isPrint rune then
    [(rune % 256).toNat]
  else if !asciiOnly && (isPrint rune || graphicOnly && isInGraphicList rune) then
    appendRune [] rune
  else
    match namedEscape rune with
    | some letter => [92, letter]
    | none =>
      if rune < 32 || rune == 127 then
        [92, 120] ++ hexDigits 2 (rune % 256).toNat
      else if !validRune rune then
        [92, 117] ++ hexDigits 4 65533
      else if rune < 65536 then
        [92, 117] ++ hexDigits 4 rune.toNat
      else [92, 85] ++ hexDigits 8 rune.toNat

/-- Go 1.27.0 strconv/quote.go:64–115. Buffers are projected to visible bytes. -/
def appendEscapedRune (dst : List Nat) (rune : Int) (quote : Nat) (asciiOnly graphicOnly : Bool) :
    List Nat := dst ++ escaped rune quote asciiOnly graphicOnly

/-- Go 1.27.0 strconv/quote.go:54–62. -/
def appendQuotedRuneWith (dst : List Nat) (rune : Int) (quote : Nat)
    (asciiOnly graphicOnly : Bool) : List Nat :=
  let rune := if validRune rune then rune else 65533
  appendEscapedRune (dst ++ [quote]) rune quote asciiOnly graphicOnly ++ [quote]

/-- Go 1.27.0 strconv/quote.go:27–29. -/
def quoteRuneWith (rune : Int) (quote : Nat) (asciiOnly graphicOnly : Bool) : List Nat :=
  appendQuotedRuneWith [] rune quote asciiOnly graphicOnly

-- Go 1.27.0 strconv/quote.go:158–203.
def quoteRune (rune : Int) : List Nat := quoteRuneWith rune 39 false false
def quoteRuneToASCII (rune : Int) : List Nat := quoteRuneWith rune 39 true false
def quoteRuneToGraphic (rune : Int) : List Nat := quoteRuneWith rune 39 false true
def appendQuoteRune (dst : List Nat) (rune : Int) : List Nat :=
  appendQuotedRuneWith dst rune 39 false false
def appendQuoteRuneToASCII (dst : List Nat) (rune : Int) : List Nat :=
  appendQuotedRuneWith dst rune 39 true false
def appendQuoteRuneToGraphic (dst : List Nat) (rune : Int) : List Nat :=
  appendQuotedRuneWith dst rune 39 false true

theorem appendEscapedRune_backslash (dst : List Nat) (quote : Nat) (ascii graphic : Bool) :
    appendEscapedRune dst 92 quote ascii graphic = dst ++ [92, 92] := by
  simp [appendEscapedRune, escaped]

theorem appendQuotedRuneWith_prefix (dst : List Nat) (rune : Int) (quote : Nat)
    (ascii graphic : Bool) :
    appendQuotedRuneWith dst rune quote ascii graphic =
      dst ++ quoteRuneWith rune quote ascii graphic := by
  simp [appendQuotedRuneWith, quoteRuneWith, appendEscapedRune, List.append_assoc]

theorem quoteRuneWith_invalid (rune : Int) (quote : Nat) (ascii graphic : Bool)
    (invalid : validRune rune = false) :
    quoteRuneWith rune quote ascii graphic = quoteRuneWith 65533 quote ascii graphic := by
  have replacementValid : validRune 65533 = true := by decide
  simp [quoteRuneWith, appendQuotedRuneWith, invalid, replacementValid]

theorem quoteRune_invalid (rune : Int) (invalid : validRune rune = false) :
    quoteRune rune = quoteRune 65533 :=
  quoteRuneWith_invalid rune 39 false false invalid

theorem quoteRuneToASCII_invalid (rune : Int) (invalid : validRune rune = false) :
    quoteRuneToASCII rune = quoteRuneToASCII 65533 :=
  quoteRuneWith_invalid rune 39 true false invalid

theorem quoteRuneToGraphic_invalid (rune : Int) (invalid : validRune rune = false) :
    quoteRuneToGraphic rune = quoteRuneToGraphic 65533 :=
  quoteRuneWith_invalid rune 39 false true invalid

theorem appendQuoteRune_prefix (dst : List Nat) (rune : Int) :
    appendQuoteRune dst rune = dst ++ quoteRune rune :=
  appendQuotedRuneWith_prefix dst rune 39 false false

theorem appendQuoteRuneToASCII_prefix (dst : List Nat) (rune : Int) :
    appendQuoteRuneToASCII dst rune = dst ++ quoteRuneToASCII rune :=
  appendQuotedRuneWith_prefix dst rune 39 true false

theorem appendQuoteRuneToGraphic_prefix (dst : List Nat) (rune : Int) :
    appendQuoteRuneToGraphic dst rune = dst ++ quoteRuneToGraphic rune :=
  appendQuotedRuneWith_prefix dst rune 39 false true

end GoLean.Strconv.QuoteRune
