import GoLean.Strconv.Unhex
import GoLean.Unicode.Utf8.AppendRune
import GoLean.Unicode.Utf8.DecodeRuneInString
import GoLean.Unicode.Utf8.ValidString

namespace GoLean.Strconv.Unquote

open GoLean.Unicode.Utf8 (appendRune decodeRuneInString validRune validString)

structure Character where
  value : Nat
  multibyte : Bool
  tail : List Nat
  deriving DecidableEq

private def named : Nat → Option Nat
  | 97 => some 7
  | 98 => some 8
  | 102 => some 12
  | 110 => some 10
  | 114 => some 13
  | 116 => some 9
  | 118 => some 11
  | 92 => some 92
  | _ => none

private def numeric (count base value : Nat) (digit : Nat → Option Nat)
    (input : List Nat) : Option (Nat × List Nat) :=
  match count, input with
  | 0, rest => some (value, rest)
  | _ + 1, [] => none
  | left + 1, head :: tail => do
    let x ← digit head
    numeric left base (base * value + x) digit tail

private def hex (c : Nat) : Option Nat :=
  let (digit, ok) := GoLean.Strconv.unhex (UInt8.ofNat c)
  if ok then some digit else none

private def octal (c : Nat) : Option Nat :=
  if 48 ≤ c ∧ c ≤ 55 then some (c - 48) else none

private def escapedChar (quote : Nat) : List Nat → Option Character
  | [] => none
  | esc :: tail => do
    if let some value := named esc then
      return ⟨value, false, tail⟩
    if esc == 120 || esc == 117 || esc == 85 then
      let count := if esc == 120 then 2 else if esc == 117 then 4 else 8
      let (value, rest) ← numeric count 16 0 hex tail
      if esc == 120 then return ⟨value, false, rest⟩
      else if validRune value then return ⟨value, true, rest⟩
      else none
    else if let some first := octal esc then
      let (value, rest) ← numeric 2 8 first octal tail
      if value ≤ 255 then return ⟨value, false, rest⟩ else none
    else if (esc == 34 || esc == 39) && esc == quote then
      return ⟨esc, false, tail⟩
    else none

/-- Go 1.27.0 strconv/quote.go:255–364. None represents the ErrSyntax
result with all other named return values zero. Eight hex digits that
overflow signed int32 are invalid Unicode scalars in either interpretation. -/
def unquoteChar (input : List Nat) (quote : Nat) : Option Character :=
  match input with
  | [] => none
  | first :: tail =>
    if first == quote && (quote == 34 || quote == 39) then none
    else if first ≥ 128 then
      let (rune, width) := decodeRuneInString input
      some ⟨rune, true, input.drop width⟩
    else if first != 92 then some ⟨first, false, tail⟩
    else escapedChar quote tail

private def initialValid (quote : Nat) (body : List Nat) : Bool :=
  if quote == 34 then validString 64 body
  else
    let (rune, width) := decodeRuneInString body
    width == body.length && (rune != 65533 || width != 1)

private def interpreted (quote : Nat) (unescape : Bool) : Nat → List Nat →
    Option (List Nat × List Nat)
  | 0, _ | _, [] => none
  | fuel + 1, first :: rest => do
    if first == quote then return ([], rest)
    if first == 10 then none else do
      let ch ← unquoteChar (first :: rest) quote
      let visible := if !unescape then []
        else if ch.value < 128 || !ch.multibyte then [ch.value % 256]
        else appendRune [] ch.value
      if quote == 39 then
        match ch.tail with
        | endQuote :: suffix => if endQuote == quote then some (visible, suffix) else none
        | [] => none
      else
        let (tail, suffix) ← interpreted quote unescape fuel ch.tail
        return (visible ++ tail, suffix)

/-- Go 1.27.0 strconv/quote.go:391–491. The option records the out and
remaining input on success. Syntax failure has empty output and the original
input as its remaining suffix. -/
def unquotePrefix (input : List Nat) (unescape : Bool) : Option (List Nat × List Nat) := do
  let quote :: raw := input | none
  let body := raw.takeWhile (· != quote)
  let closing :: suffix := raw.drop body.length | none
  let literalBytes := quote :: body ++ [closing]
  if quote == 96 then
    return (if unescape then body.filter (· != 13) else literalBytes, suffix)
  else if quote == 34 || quote == 39 then
    if !body.contains 92 && !body.contains 10 && initialValid quote body then
      return (if unescape then body else literalBytes, suffix)
    else
      let (out, remaining) ← interpreted quote unescape raw.length raw
      return (if unescape then out else input.take (input.length - remaining.length), remaining)
  else none

/-- Go 1.27.0 strconv/quote.go:368–371. -/
def quotedPrefix (input : List Nat) : Option (List Nat) :=
  (unquotePrefix input false).map Prod.fst

/-- Go 1.27.0 strconv/quote.go:379–385. -/
def unquote (input : List Nat) : Option (List Nat) := do
  let (value, remaining) ← unquotePrefix input true
  if remaining.isEmpty then some value else none

theorem unquoteChar_bareDelimiter (quote : Nat) (tail : List Nat)
    (quoted : quote = 34 ∨ quote = 39) :
    unquoteChar (quote :: tail) quote = none := by
  rcases quoted with (rfl | rfl) <;> rfl

theorem unquotePrefix_raw (body suffix : List Nat) (decode : Bool)
    (withoutDelimiter : ∀ byte ∈ body, byte ≠ 96) :
    unquotePrefix (96 :: body ++ 96 :: suffix) decode =
      some ((if decode then body.filter (· != 13) else 96 :: body ++ [96]), suffix) := by
  have noQuote : ∀ byte ∈ body, (byte != 96) = true := by
    intro byte member
    exact bne_iff_ne.mpr (withoutDelimiter byte member)
  simp [unquotePrefix, List.takeWhile_append_of_pos noQuote]

theorem quotedPrefix_raw (body suffix : List Nat)
    (withoutDelimiter : ∀ byte ∈ body, byte ≠ 96) :
    quotedPrefix (96 :: body ++ 96 :: suffix) = some (96 :: body ++ [96]) := by
  rw [quotedPrefix, unquotePrefix_raw body suffix false withoutDelimiter]
  rfl

theorem unquote_rejectsTrailing (input value : List Nat) (next : Nat) (tail : List Nat)
    (parsed : unquotePrefix input true = some (value, next :: tail)) :
    unquote input = none := by
  simp [unquote, parsed]

end GoLean.Strconv.Unquote
