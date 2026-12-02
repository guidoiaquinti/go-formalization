import GoLean.Encoding.Json.Wire.Lexical
import GoLean.Encoding.Json.Wire.Diagnostics

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/jsontext/decode.go:1075–1133.
Buffered arrays of Boolean and null literals. Coordinates are relative
to the supplied buffer. Issue suffixes identify failing element indexes. -/
def consumeArray (input : List Nat) (offset depth : Nat) : Nat × String :=
  if input[offset]? != some 91 then (offset, "bad-start")
  else if depth == 10001 then (offset, "depth")
  else
    let pos := skipSpace (offset + 1)
    if input[pos]? == some 93 then (pos + 1, "ok")
    else loop input.length pos 0
where
  skipSpace (pos : Nat) := pos + Wire.consumeWhitespace (input.drop pos)
  loop : Nat → Nat → Nat → Nat × String
  | 0, pos, _ => (pos, "eof")
  | fuel + 1, pos, index =>
    let pos := skipSpace pos
    match input[pos]? with
    | none => (pos, "eof")
    | some first =>
      let literal := match first with
        | 110 => [110, 117, 108, 108]
        | 102 => [102, 97, 108, 115, 101]
        | 116 => [116, 114, 117, 101]
        | _ => []
      let (matched, _) := Wire.consumeLiteral (input.drop pos) literal
      if literal.isEmpty || matched != literal.length then (pos + matched, s!"element/{index}")
      else
        let pos := skipSpace (pos + matched)
        match input[pos]? with
        | none => (pos, "eof")
        | some 44 => loop fuel (pos + 1) (index + 1)
        | some 93 => (pos + 1, "ok")
        | _ => (pos, "delimiter")

theorem consumeArray_maxDepth (input : List Nat) (offset : Nat)
    (openArray : input[offset]? = some 91) :
    consumeArray input offset 10001 = (offset, "depth") := by
  simp [consumeArray, openArray]

theorem consumeArray_trailingComma :
    consumeArray [91, 116, 114, 117, 101, 44, 93] 0 1 = (6, "element/1") := rfl

end GoLean.Encoding.Json
