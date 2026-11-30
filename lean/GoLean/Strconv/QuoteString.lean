import GoLean.Strconv.QuoteRune
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Strconv.QuoteString

open GoLean.Strconv.QuoteRune (appendEscapedRune hexDigits)
open GoLean.Unicode.Utf8 (decodeRuneInString)

private def quotedBody (quote : Nat) (ascii graphic : Bool) : Nat → List Nat → List Nat
  | 0, _ | _, [] => []
  | fuel + 1, first :: rest =>
    let raw := first :: rest
    let (rune, width) := decodeRuneInString raw
    let body := if width == 1 && rune == 65533 then
      [92, 120] ++ hexDigits 2 first
    else appendEscapedRune [] rune quote ascii graphic
    body ++ quotedBody quote ascii graphic fuel (raw.drop width)

/-- Go 1.27.0 strconv/quote.go:31–52. Models visible bytes through
the input-width loop. The initial buffer-capacity check only affects storage. -/
def appendQuotedWith (dst input : List Nat) (quote : Nat) (ascii graphic : Bool) : List Nat :=
  dst ++ [quote] ++ quotedBody quote ascii graphic input.length input ++ [quote]

/-- Go 1.27.0 strconv/quote.go:23–25. -/
def quoteWith (input : List Nat) (quote : Nat) (ascii graphic : Bool) : List Nat :=
  appendQuotedWith [] input quote ascii graphic

-- Go 1.27.0 strconv/quote.go:117–156.
def quote (input : List Nat) : List Nat := quoteWith input 34 false false
def quoteToASCII (input : List Nat) : List Nat := quoteWith input 34 true false
def quoteToGraphic (input : List Nat) : List Nat := quoteWith input 34 false true
def appendQuote (dst input : List Nat) : List Nat :=
  appendQuotedWith dst input 34 false false
def appendQuoteToASCII (dst input : List Nat) : List Nat :=
  appendQuotedWith dst input 34 true false
def appendQuoteToGraphic (dst input : List Nat) : List Nat :=
  appendQuotedWith dst input 34 false true

theorem appendQuotedWith_prefix (dst input : List Nat) (delimiter : Nat)
    (ascii graphic : Bool) :
    appendQuotedWith dst input delimiter ascii graphic =
      dst ++ quoteWith input delimiter ascii graphic := by
  simp [quoteWith, appendQuotedWith, List.append_assoc]

theorem quoteWith_malformedByte (byte delimiter : Nat) (ascii graphic : Bool)
    (nonASCII : 128 ≤ byte) :
    quoteWith [byte] delimiter ascii graphic = [delimiter, 92, 120] ++ hexDigits 2 byte ++ [delimiter] := by
  have malformed := GoLean.Unicode.Utf8.decodeRuneInString_error byte [] nonASCII rfl
  simp [quoteWith, appendQuotedWith, quotedBody, malformed]

theorem quote_malformedByte (byte : Nat) (nonASCII : 128 ≤ byte) :
    quote [byte] = [34, 92, 120] ++ hexDigits 2 byte ++ [34] :=
  quoteWith_malformedByte byte 34 false false nonASCII

theorem quoteToASCII_malformedByte (byte : Nat) (nonASCII : 128 ≤ byte) :
    quoteToASCII [byte] = [34, 92, 120] ++ hexDigits 2 byte ++ [34] :=
  quoteWith_malformedByte byte 34 true false nonASCII

theorem quoteToGraphic_malformedByte (byte : Nat) (nonASCII : 128 ≤ byte) :
    quoteToGraphic [byte] = [34, 92, 120] ++ hexDigits 2 byte ++ [34] :=
  quoteWith_malformedByte byte 34 false true nonASCII

theorem appendQuote_prefix (dst input : List Nat) :
    appendQuote dst input = dst ++ quote input :=
  appendQuotedWith_prefix dst input 34 false false

theorem appendQuoteToASCII_prefix (dst input : List Nat) :
    appendQuoteToASCII dst input = dst ++ quoteToASCII input :=
  appendQuotedWith_prefix dst input 34 true false

theorem appendQuoteToGraphic_prefix (dst input : List Nat) :
    appendQuoteToGraphic dst input = dst ++ quoteToGraphic input :=
  appendQuotedWith_prefix dst input 34 false true

end GoLean.Strconv.QuoteString
