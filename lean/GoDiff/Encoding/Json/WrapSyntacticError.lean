import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.WrapSyntacticError

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [mode, err, suffix, legacy, offset] := row | throw (IO.userError "expected five fields")
  let state := match mode with
    | 0 => SyntaxState.encoder
    | 1 => .root
    | 2 => .array
    | _ => .object
  let cause := match err with
    | 0 => SyntaxCause.eof
    | 1 => .io
    | 2 => .unexpectedEOF
    | 3 => .other
    | 4 => .invalidText 3
    | _ => .mismatch
  let bytes := fun (s : String) => s.toUTF8.data.toList.map UInt8.toNat
  let pointer := bytes (if mode == 0 then "/base" else if mode == 2 then "/0"
    else if mode == 3 then "/x" else "")
  let reversed := if suffix == 0 then none else some (bytes "/b/a")
  return match wrapSyntacticError state cause reversed (legacy != 0) offset pointer (bytes "é") with
    | none => "direct"
    | some r =>
      s!"{r.offset} {r.context}|" ++ String.ofList (r.pointer.map Char.ofNat)
