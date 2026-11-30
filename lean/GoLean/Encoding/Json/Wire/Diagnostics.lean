import GoLean.Net.Url.ErrorMethods
import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Encoding.Json.Wire

open GoLean.Unicode.Utf8

private def ascii (s : String) : List Nat := s.toList.map Char.toNat

private def quotedBody (b : List Nat) : List Nat :=
  (GoLean.Net.Url.quoteGoString b).dropLast.drop 1

def quoteRune (bytes : List Nat) : List Nat :=
  let (rune, size) := decodeRuneInString bytes
  let body :=
    if rune == 39 then [92, 39]
    else if rune == 34 then [34]
    else if size == 0 then [239, 191, 189]
    else quotedBody (bytes.take size)
  39 :: body ++ [39]

structure InvalidText where
  label : List Nat
  what : List Nat
  location : List Nat

def newInvalidCharacterError (bytes location : List Nat) : InvalidText :=
  ⟨ascii "character", bytes.take (decodeRuneInString bytes).2, location⟩

def newInvalidEscapeSequenceError (bytes : List Nat) : InvalidText :=
  ⟨if bytes.length > 6 then ascii "surrogate pair" else ascii "escape sequence", bytes, ascii "in string"⟩

private def unicodeSpace (r : Nat) : Bool :=
  [9, 10, 11, 12, 13, 32, 0x85, 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000].contains r ||
    (0x2000 ≤ r && r ≤ 0x200a)

private def needsDiagnosticEscape : Nat → List Nat → Bool
  | fuel + 1, bytes@(_ :: _) =>
    let (r, n) := decodeRuneInString bytes
    let raw := bytes.take n
    let printable := r == 34 || r == 92 || quotedBody raw == raw
    r == 96 || r == 0xfffd || unicodeSpace r || !printable ||
      needsDiagnosticEscape fuel (bytes.drop n)
  | _, _ => false

def invalidTextError (e : InvalidText) : List Nat :=
  let (_, width) := decodeRuneInString e.what
  let what := if width != 0 && width == e.what.length then quoteRune e.what
    else if needsDiagnosticEscape e.what.length e.what then GoLean.Net.Url.quoteGoString e.what
    else 96 :: e.what ++ [96]
  let message := ascii "invalid " ++ e.label ++ [32] ++ what ++ [32] ++ e.location
  if message.getLast? == some 32 then message.dropLast else message

private def scanLiteral : List Nat → List Nat → List Nat → Nat → Nat × List Nat
  | _, [], _, i => (i, [])
  | [], _ :: _, _, i => (i, ascii "unexpected EOF")
  | bytes@(b :: bs), l :: ls, literal, i =>
    if b == l then scanLiteral bs ls literal (i + 1)
    else
      let location := ascii "in literal " ++ literal ++ ascii " (expecting " ++
        quoteRune (appendRune [] l) ++ [41]
      (i, invalidTextError (newInvalidCharacterError bytes location))

def consumeLiteral (bytes literal : List Nat) : Nat × List Nat :=
  scanLiteral bytes literal literal 0

private def trimStringBody : List Nat → List Nat
  | 34 :: b :: rest => if b == 92 then trimStringBody (b :: rest) else b :: rest
  | _ :: b :: rest => trimStringBody (b :: rest)
  | [34] => []
  | rest => rest

def trimSuffixString (bytes : List Nat) : List Nat :=
  let reversed := bytes.reverse
  let reversed := if reversed.head? == some 34 then reversed.drop 1 else reversed
  (trimStringBody reversed).reverse

theorem quoteRune_singleQuote : quoteRune [39] = [39, 92, 39, 39] := rfl
theorem newInvalidCharacterError_empty : (newInvalidCharacterError [] []).what = [] := rfl
theorem newInvalidEscapeSequenceError_long :
    (newInvalidEscapeSequenceError [0, 0, 0, 0, 0, 0, 0]).label =
      [115,117,114,114,111,103,97,116,101,32,112,97,105,114] := rfl
theorem invalidTextError_emptyWhat :
    invalidTextError ⟨[], [], []⟩ = [105,110,118,97,108,105,100,32,32,96,96] := rfl
theorem consumeLiteral_prefix : consumeLiteral [110,117,108,108,255] [110,117,108,108] = (4, []) := rfl
theorem trimSuffixString_emptyToken : trimSuffixString [32,34,34] = [32] := rfl

end GoLean.Encoding.Json.Wire
