import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.CompileSingle

open GoLean.Encoding.Gob

private def scalarFor : Int → Scalar
  | 0 => .signed | 1 => .unsigned | 2 => .boolean | 3 => .interfaceKind | _ => .stringKind

def main : IO Unit := runTuple fun row => do
  let op :: wire :: target :: bytes := row | throw (IO.userError "incomplete compiler profile")
  let compiled := if op == 0 then decoderCompileSingle (scalarFor wire) (scalarFor target)
    else .ok (decoderCompileIgnoreSingle (scalarFor wire))
  match compiled with
  | .error status => return status
  | .ok engine =>
    let some (result, remaining) := runSingletonEngine engine (bytes.map Int.toNat) |
      throw (IO.userError "incomplete canonical singleton")
    return s!"{engine.instructionCount}:{engine.field}:{(result.map toString).getD "discard"}:{remaining}"
