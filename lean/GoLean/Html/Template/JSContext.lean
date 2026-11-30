import GoLean.Strings.TrimSpace
import GoLean.Unicode.Utf8.DecodeLastRune
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Html.Template.JSContext

/-- Go 1.27.0 html/template/js.go:434–446. -/
def isJSIdentPart (r : Int) : Bool :=
  r == 36 || (48 ≤ r && r ≤ 57) || (65 ≤ r && r ≤ 90) ||
    r == 95 || (97 ≤ r && r ≤ 122)

private def jsSpace (r : Nat) : Bool :=
  (9 ≤ r && r ≤ 13) || r == 32 || r == 0xa0 || r == 0x1680 ||
    (0x2000 ≤ r && r ≤ 0x200a) || r == 0x2028 || r == 0x2029 ||
    r == 0x202f || r == 0x205f || r == 0x3000 || r == 0xfeff

private def trimJS : Nat → List Nat → List Nat
  | 0, input => input
  | fuel + 1, input =>
    let (rune, consumed) := GoLean.Unicode.Utf8.decodeLastRune input
    if jsSpace rune then trimJS fuel (input.take (input.length - consumed)) else input

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def preceders : List (List Nat) :=
  ["break", "case", "continue", "delete", "do", "else", "finally", "in", "instanceof",
    "return", "throw", "try", "typeof", "void"].map ascii

/-- Go 1.27.0 html/template/js.go:16–130 and context.go:252–262.
The byte lookbehind is a token heuristic, using 0 for regexp and 1 for division. -/
def nextJSCtx (input : List Nat) (preceding : BitVec 8) : BitVec 8 :=
  match (trimJS input.length input).reverse with
  | [] => preceding
  | ch :: earlier =>
    if ch == 43 || ch == 45 then
      if ((ch :: earlier).takeWhile (· == ch)).length % 2 == 1 then 0 else 1
    else if ch == 46 then
      let previous := earlier.head?.getD 0
      if 48 ≤ previous && previous ≤ 57 then 1 else 0
    else if (ascii ",<>=*%&|^?!~([:;{}").contains ch then 0
    else
      let word := ((ch :: earlier).takeWhile fun b : Nat => isJSIdentPart (Int.ofNat b)).reverse
      if preceders.contains word then 0 else 1

private def mimeNames : List (List Nat) :=
  ["", "application/ecmascript", "application/javascript", "application/json",
    "application/ld+json", "application/x-ecmascript", "application/x-javascript",
    "module", "text/ecmascript", "text/javascript", "text/javascript1.0",
    "text/javascript1.1", "text/javascript1.2", "text/javascript1.3", "text/javascript1.4",
    "text/javascript1.5", "text/jscript", "text/livescript", "text/x-ecmascript",
    "text/x-javascript"].map ascii

private def lowerForASCIIResult : Nat → List Nat → List Nat
  | 0, _ | _, [] => []
  | fuel + 1, b :: rest =>
    let raw := b :: rest
    let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString raw
    let next :=
      if 65 ≤ rune && rune ≤ 90 then [rune + 32]
      else if rune == 0x0130 then [105]
      else if rune == 0x212a then [107]
      else raw.take width
    next ++ lowerForASCIIResult fuel (raw.drop width)

/-- Go 1.27.0 html/template/js.go:453–490. The name table is ASCII. The only
non-ASCII Unicode 17.0 simple lowercase mappings into ASCII are U+0130 and U+212A.
Non-ASCII whitespace is preserved for the subsequent TrimSpace step. -/
def isJSType (mime : List Nat) : Bool :=
  let bare := mime.takeWhile (· != 59)
  let lower := lowerForASCIIResult bare.length bare
  let trimmed := GoLean.Strings.trimSpace (lower.map (BitVec.ofNat 8))
  mimeNames.contains (trimmed.map BitVec.toNat)

/-- Go 1.27.0 html/template/jsctx_string.go:15–26. -/
def jsCtxString (context : BitVec 8) : String :=
  let names := "jsCtxRegexpjsCtxDivOpjsCtxUnknown"
  let edges := #[0, 11, 21, 33]
  let index := context.toNat
  if index ≥ 3 then "jsCtx(" ++ toString index ++ ")"
  else String.ofList ((names.toList.drop edges[index]!).take (edges[index+1]! - edges[index]!))

theorem isJSIdentPart_nonASCII (r : Int) (large : 128 ≤ r) :
    isJSIdentPart r = false := by
  have dollar : r ≠ 36 := by omega
  have under : r ≠ 95 := by omega
  have digit : ¬ r ≤ 57 := by omega
  have upper : ¬ r ≤ 90 := by omega
  have lower : ¬ r ≤ 122 := by omega
  simp [isJSIdentPart, dollar, under, digit, upper, lower]

theorem nextJSCtx_empty (preceding : BitVec 8) : nextJSCtx [] preceding = preceding := rfl

theorem nextJSCtx_plusPair (preceding : BitVec 8) : nextJSCtx [43, 43] preceding = 1 := rfl

theorem isJSType_parameterOnly (parameters : List Nat) : isJSType (59 :: parameters) = true := rfl

theorem jsCtxString_unknown (context : BitVec 8) (unknown : 3 ≤ context.toNat) :
    jsCtxString context = "jsCtx(" ++ toString context.toNat ++ ")" := by
  simp [jsCtxString, unknown]

end GoLean.Html.Template.JSContext
