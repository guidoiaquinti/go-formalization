import GoLean.Encoding.Json.IsLetterOrDigit
import GoLean.Strconv.Unquote

namespace GoLean.Encoding.Json

open GoLean.Unicode.Utf8 (decodeRuneInString)

private def identifierSize : Nat → List Nat → Nat
  | fuel + 1, bytes@(_ :: _) =>
    let (r, n) := decodeRuneInString bytes
    if isTagLetterOrDigit (Int.ofNat r) then n + identifierSize fuel (bytes.drop n) else 0
  | _, _ => 0

private def quoteOption (input : List Nat) (escaped : Bool) (out : List Nat)
    (position : Nat) : Option (List Nat × Nat) :=
  match input with
  | [] => none
  | b :: rest =>
    if escaped then
      quoteOption rest false ((if b == 39 then out.dropLast else out) ++ [b]) (position + 1)
    else if b == 39 then some (out ++ [34], position + 1)
    else
      let extra := if b == 34 then [92, 34] else [b]
      quoteOption rest (b == 92) (out ++ extra) (position + 1)

/-- Go 1.27.0 encoding/json/v2/fields.go:576–640.
Returns bytes, consumed byte count, and a coarse diagnostic category. -/
def consumeTagOption (input : List Nat) (allowQuoted : Bool) : List Nat × Nat × String :=
  let fallback := input.takeWhile (· != 44)
  let (r, _) := decodeRuneInString input
  let letter := if r < 128 then (65 ≤ r && r ≤ 90) || (97 ≤ r && r ≤ 122) else isTagLetter r
  if r == 95 || letter then
    let size := identifierSize input.length input
    (input.take size, size, "ok")
  else if r == 39 && allowQuoted then
    match quoteOption input.tail false [34] 1 with
    | none => (fallback, fallback.length, "unterminated")
    | some (quoted, size) =>
      match GoLean.Strconv.Unquote.unquote quoted with
      | none => (fallback, fallback.length, "badquote")
      | some value => (value, size, "ok")
  else
    (fallback, fallback.length, if input.isEmpty then "eof" else "start")

theorem consumeTagOption_quotedComma :
    consumeTagOption [39, 97, 44, 98, 39, 44] true = ([97, 44, 98], 5, "ok") := by decide

theorem consumeTagOption_disallowedQuote :
    consumeTagOption [39, 97, 44, 98, 39, 44] false = ([39, 97], 2, "start") := by decide

end GoLean.Encoding.Json
