import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.EventString

open GoLean.Internal.Trace.Raw

private def render (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let kind :: sameVersion :: failed :: present :: count :: terms := row
    | throw (IO.userError "expected event profile, writer state and bytes")
  let args ← (terms.take count.toNat).mapM (wordInput 64)
  let data := if present == 0 then none else some ((terms.drop count.toNat).map Int.toNat)
  let (name, names, stack) := match kind with
    | 0 => ("Stack", ["id", "nframes"], true)
    | 1 => ("String", ["id"], false)
    | _ => ("Frequency", ["freq"], false)
  let values := args.map BitVec.toNat
  let (code, output) := textWriterWriteEvent (sameVersion != 0) (failed != 0) name names stack values data
  return s!"{render (eventString name names stack values data)}|{code}|{(output.map render).getD "-"}"
