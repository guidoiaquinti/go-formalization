import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecodeDispatch

open GoLean.Encoding.Gob

private def targetFor : Int → DispatchTarget
  | 0 => .signed | 1 => .boolean | 2 => .matchingStruct | 3 => .wrongField
  | 4 => .noMatchingFields | 5 => .emptyStruct | _ => .discard

private def compileText : Except String DispatchEngine → String
  | .error status => status
  | .ok (.scalar engine) => s!"{engine.instructionCount}:1:1"
  | .ok (.structFields active) =>
    let bits := String.intercalate "" (active.map (fun b => if b then "1" else "0"))
    s!"{(active.filter id).length}:{active.length}:{bits}"

def main : IO Unit := runTuple fun row => do
  let kind :: mode :: bytes := row | throw (IO.userError "incomplete dispatch profile")
  let target := targetFor mode
  let payload := bytes.map Int.toNat
  let compile := compileText (decoderCompileDec (kind == 1) target)
  let some decode := decoderDecodeValueDispatch (kind == 1) target payload |
    throw (IO.userError "incomplete canonical dispatch payload")
  return compile ++ "|" ++ decode
