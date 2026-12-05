import GoDiff.Math.Bits.Tuple
import GoLean.IO.NopCloser

def main : IO Unit := runTuple fun row => do
  let [writer, count, failure] := row | throw (IO.userError "expected writer, count and error tag")
  let delegate := if failure < 0 then none else
    some (fun (endpoint : Int) => s!"{endpoint} {count} {failure}")
  return match GoLean.IO.nopCloserWriterToWriteTo writer delegate with
  | .error _ => "assertion panic"
  | .ok result => result
