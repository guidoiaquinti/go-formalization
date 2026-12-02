import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Des.Feistel
import GoLean.Crypto.Des.InitFeistelBox

def main (args : List String) : IO Unit := do
  let [path] := args | throw (IO.userError "expected table fixture path")
  let contents ← IO.FS.readFile path
  let firstLine := (contents.splitOn "\n").head!
  let some values := (firstLine.splitOn " ").mapM String.toInt? |
    throw (IO.userError "expected unsigned table entries")
  if values.length != 512 then
    throw (IO.userError "expected eight tables with 64 entries each")
  let actual := (← values.mapM (wordInput 32)).toArray
  let table := (List.finRange 8).flatMap (fun box =>
    (List.finRange 64).map (GoLean.Crypto.Des.initFeistelBox box)) |>.toArray
  if table != actual then
    throw (IO.userError "Feistel initialization differs from Go")
  runTuple fun row => do
    let [l, r, k0, k1] := row | throw (IO.userError "expected two halves and two subkeys")
    let (left, right) := GoLean.Crypto.Des.feistel (fun box entry => table[box * 64 + entry]!)
      (← wordInput 32 l) (← wordInput 32 r) (← wordInput 64 k0) (← wordInput 64 k1)
    return s!"{left.toNat} {right.toNat}"
