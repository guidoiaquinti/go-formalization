import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.WriterAddFS

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let [mode, target, payload] := row | throw (IO.userError "expected failure mode, entry position and payload")
  let root : AddFSEntry := ⟨".", true, false, if mode == 1 then 1 else if mode == 2 && target == 5 then 2 else 0, 0, 0, 0, 0⟩
  let names := ["a", "d", "d/b", "d/c", "z"]
  let entries := names.zipIdx.flatMap fun (name, i) =>
    let bad := Int.ofNat i == target
    let directory := i == 1
    let stage (n : Int) := bad && mode == n
    let entry : AddFSEntry := ⟨name, directory, !stage 4, 0,
      if stage 3 then 3 else 0, if !directory && stage 5 then 5 else 0,
      if stage 6 then 6 else 0, if stage 7 then 7 else if stage 9 && payload != 0 then 9 else 0⟩
    if directory && stage 2 then [entry, {entry with walkError := 2}] else [entry]
  let receipt := writerAddFS (root :: entries)
  return s!"{receipt.error}|{String.intercalate "," receipt.headers}|{String.intercalate "," receipt.opened}|{String.intercalate "," receipt.closed}"
