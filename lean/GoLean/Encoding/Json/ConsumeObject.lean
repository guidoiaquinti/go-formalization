import GoLean.Encoding.Json.ConsumeValue
import GoLean.Encoding.Json.Pointer

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/jsontext/decode.go:972–1072.
Buffered object scanner with strict UTF-8 and supported member values
from consumeDecoderValue. Pointer suffixes use decoded member names. -/
def consumeObject (input : List Nat) (offset depth : Nat) (allowDuplicate : Bool) :
    Nat × String × List Nat :=
  if input[offset]? != some 123 then (offset, "bad-start", [])
  else if depth == 10001 then (offset, "depth", [])
  else
    let pos := space (offset + 1)
    if input[pos]? == some 125 then (pos + 1, "ok", [])
    else loop input.length pos []
where
  space (pos : Nat) := pos + Wire.consumeWhitespace (input.drop pos)
  loop : Nat → Nat → List (List Nat) → Nat × String × List Nat
  | 0, pos, _ => (pos, "eof", [])
  | fuel + 1, pos, names =>
    let start := space pos
    if start >= input.length then (start, "eof", [])
    else
      let tail := input.drop start
      let scan := Wire.StringRead.consumeString 0 tail true
      match scan.issue with
      | .ok =>
        let quoted := tail.take scan.position
        let name := (Wire.StringRead.appendUnquote [] quoted).1
        let pointer := Pointer.appendToken [] name
        let colon := space (start + scan.position)
        if !allowDuplicate && names.contains name then (start, "duplicate", pointer)
        else if colon >= input.length then (colon, "eof", pointer)
        else if input[colon]? != some 58 then (colon, "colon", pointer)
        else
          let value := space (colon + 1)
          if value >= input.length then (value, "eof", pointer)
          else
            let (size, outcome) := consumeDecoderValue (input.drop value) false []
            match outcome with
            | .done =>
              let endPos := space (value + size)
              match input[endPos]? with
              | none => (endPos, "eof", [])
              | some 125 => (endPos + 1, "ok", [])
              | some 44 => loop fuel (endPos + 1) (name :: names)
              | _ => (endPos, "delimiter", [])
            | .eof => (value + size, "eof", pointer)
            | _ => (value + size, "value", pointer)
      | .eof => (start + scan.position, "eof", [])
      | _ => (start + scan.position, "name", [])

theorem consumeObject_maxDepth (input : List Nat) (offset : Nat) (allow : Bool)
    (openObject : input[offset]? = some 123) :
    consumeObject input offset 10001 allow = (offset, "depth", []) := by
  simp [consumeObject, openObject]

theorem consumeObject_escapedDuplicate :
    consumeObject ("{\"a\":null,\"\\u0061\":false}".toUTF8.data.toList.map UInt8.toNat) 0 1 false =
      (10, "duplicate", [47, 97]) := by decide

end GoLean.Encoding.Json
