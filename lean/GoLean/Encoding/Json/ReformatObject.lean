import GoLean.Encoding.Json.ReformatValue
import GoLean.Encoding.Json.EncoderDelimWhitespace

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/jsontext/encode.go:716–823.
Returns partial output, consumed input bytes and a diagnostic category. -/
def reformatObject (dst src : List Nat) (depth : Nat)
    (comma colon multiline allowDuplicate : Bool) (formatValue : ReformatContainer) :
    List Nat × Nat × String :=
  if src.head? != some 123 then (dst, 0, "bad-start")
  else if depth == 10001 then (dst, 0, "depth")
  else
    let pos := space 1
    let out := dst ++ [123]
    if src[pos]? == some 125 then (out ++ [125], pos + 1, "ok")
    else if pos >= src.length then (out, pos, "eof")
    else loop src.length out pos []
where
  space (pos : Nat) := pos + Wire.consumeWhitespace (src.drop pos)
  indentAt (out : List Nat) (level : Nat) :=
    if multiline then appendEncoderIndent out [] [32, 32] (Int.ofNat level) else out
  loop : Nat → List Nat → Nat → List (List Nat) → List Nat × Nat × String
  | 0, out, pos, _ => (out, pos, "eof")
  | fuel + 1, out, pos, names =>
    let out := indentAt out (depth + 1)
    let pos := space pos
    if pos >= src.length then (out, pos, "eof")
    else
      let tail := src.drop pos
      let (out, size, issue) := Wire.StringRead.reformatString out tail false false false false
      match issue with
      | .ok =>
        let name := (Wire.StringRead.appendUnquote [] (tail.take size)).1
        let colonPos := space (pos + size)
        if !allowDuplicate && names.contains name then (out, pos, "duplicate")
        else if colonPos >= src.length then (out, colonPos, "eof")
        else if src[colonPos]? != some 58 then (out, colonPos, "colon")
        else
          let out := out ++ (if colon then [58, 32] else [58])
          let valuePos := space (colonPos + 1)
          if valuePos >= src.length then (out, valuePos, "eof")
          else
            let (out, count, issue) := formatValue out (src.drop valuePos) (depth + 1)
            let pos := valuePos + count
            if issue != 0 then (out, pos, if issue == 1 then "eof" else "value")
            else
              let pos := space pos
              match src[pos]? with
              | none => (out, pos, "eof")
              | some 44 =>
                loop fuel (out ++ (if comma then [44, 32] else [44])) (pos + 1) (name :: names)
              | some 125 => (indentAt out depth ++ [125], pos + 1, "ok")
              | _ => (out, pos, "delimiter")
      | .eof => (out, pos + size, "eof")
      | _ => (out, pos + size, "name")

theorem reformatObject_depth (out rest : List Nat) (comma colon multi dup : Bool)
    (value : ReformatContainer) :
    reformatObject out (123 :: rest) 10001 comma colon multi dup value =
      (out, 0, "depth") := rfl

theorem reformatObject_empty (out rest : List Nat) (comma colon multi dup : Bool)
    (value : ReformatContainer) :
    reformatObject out (123 :: 125 :: rest) 1 comma colon multi dup value =
      (out ++ [123] ++ [125], 2, "ok") := rfl

end GoLean.Encoding.Json
