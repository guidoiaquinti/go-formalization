import GoLean.Encoding.Json.ValueTokens
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.ValueTokens
open GoLean.Encoding.Json.Wire.StringRead (Issue)

private def bytes (raw : Bytes) : String := String.intercalate "," (raw.map toString)
private def optionalBytes (raw : Option Bytes) : String := (raw.map fun b => "x" ++ bytes b).getD "-"

private def receipt (t : Token) : String :=
  let raw := match t.raw with
    | none => "-"
    | some r => s!"{r.global},{r.valid},{bytes r.bytes}"
  s!"{raw}:{bytes t.text}:{t.word.toNat}"

private def issueWire : Issue → String
  | .ok => "ok"
  | .eof => "eof"
  | .utf8 => "utf8"
  | .syntax msg => "syntax:" ++ bytes msg

private def render (rendered : α → String) : Except Bytes α → String
  | .ok v => rendered v
  | .error issue => "panic:" ++ bytes issue

def main : IO Unit := runTuple fun row => do
  let k :: mode :: b :: outWord :: visible :: nilMark :: absent :: srcOffset :: srcSize :: options ::
      rawSize :: sourceSize :: textSize :: raw := row
    | throw (IO.userError "expected JSON value and token fixture")
  let word ← wordInput 64 outWord
  let all := raw.map Int.toNat
  let backing := all.take rawSize.toNat
  let source := (all.drop rawSize.toNat).take sourceSize.toNat
  let text := (all.drop (rawSize.toNat + sourceSize.toNat)).take textSize.toNat
  let rawToken := all.drop (rawSize.toNat + sourceSize.toNat + textSize.toNat)
  let v : Value := ⟨if nilMark != 0 then none else some backing, visible.toNat⟩
  let input := if srcOffset < 0 then source else (backing.drop srcOffset.toNat).take srcSize.toNat
  let written := valueUnmarshalJSON (if absent != 0 then none else some v) input
  let write := match written with
    | .error why => why
    | .ok r => s!"{optionalBytes r.output}:{optionalBytes r.old}:{r.reused && !backing.isEmpty}"
  let value := valueMarshalJSON v
  let t := match mode with
    | 0 => ({} : Token)
    | 1 => {raw := some ⟨rawToken,0,true⟩}
    | 2 => {raw := some ⟨rawToken,0,false⟩}
    | 3 => stringToken text
    | 4 => intToken word
    | 5 => uintToken word
    | _ => globalByTag (mode.toNat - 5)
  let clone := render (fun (next, fresh) => s!"{fresh}:{receipt next}") (tokenClone t)
  let app := tokenAppendString t [100] (options.toNat.testBit 0) (options.toNat.testBit 1)
    (options.toNat.testBit 2) (options.toNat.testBit 3)
  return String.intercalate "|" [
    bytes (kindString k.toNat), toString (normalize k.toNat), optionalBytes (valueClone v),
    bytes (valueString v), s!"{bytes value.1}:{value.2 && !backing.isEmpty}", write, toString (valueKind v),
    receipt (boolToken (b != 0)), receipt (stringToken text), receipt (intToken word), receipt (uintToken word),
    render toString (tokenKind t), render toString (tokenBool t), clone, render bytes (tokenString t),
    render (fun (s, data) => s!"{bytes s}:{optionalBytes data}") (tokenStringParts t),
    render (fun (output, issue) => s!"{bytes output}:{issueWire issue}") app]
