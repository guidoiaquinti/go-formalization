import GoDiff.Math.Bits.Tuple
import GoLean.IO.CopyN

open GoLean.IO

def main : IO Unit := runTuple fun row => do
  let [limit, written, err] := row | throw (IO.userError "expected limit and copy result")
  let failure := match err with
    | 1 => some CopyFailure.eof
    | 2 => some .read
    | 3 => some .write
    | 4 => some .shortWrite
    | _ => none
  let (count, final) := copyN limit written failure
  let tag := match final with
    | none => "ok"
    | some .eof => "EOF"
    | some .read => "read"
    | some .write => "write"
    | some .shortWrite => "short write"
  return s!"{count} {tag}"
