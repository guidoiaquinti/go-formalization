import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ReformatValue

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let mode :: tail := row | throw (IO.userError "missing reformat mode")
  let opts : ReformatOptions := {
    preserve := mode == 1
    ints := mode == 2
    floats := mode == 2
    html := mode == 3 }
  let src := tail.map Int.toNat
  let object : ReformatContainer := fun dst _ _ => (dst ++ [123,125], 2, 0)
  let array : ReformatContainer := fun dst _ _ => (dst ++ [91,93], 2, 0)
  let (out, size, issue) := reformatValue opts [35] src 3 object array
  return s!"{size} {issue}|" ++ String.intercalate "," (out.map toString)
