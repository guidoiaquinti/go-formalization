import GoLean.Runtime.CallStack

open GoLean.Runtime.CallStack

def fixture (leaf outer : Nat) (boundary : String) : List Frame :=
  [⟨boundary, 0⟩, ⟨"main.leaf", leaf⟩, ⟨"main.middle", 301⟩, ⟨"main.outer", outer⟩]

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | ["caller", n] =>
      let result := caller (fixture 101 401 "runtime.Caller") n.toNat!
      output.putStrLn (result.map (fun f => s!"{f.name}:{f.line}") |>.getD "none")
    | ["callers", n, size] =>
      let frames := callers (fixture 201 401 "runtime.Callers") n.toNat! size.toNat!
      output.putStrLn (String.intercalate "," (frames.map fun f => s!"{f.name}:{f.line}"))
    | ["lookup", key, a, b, c] =>
      let table := [(a.toNat!, "main.leaf"), (b.toNat!, "main.middle"), (c.toNat!, "main.outer")]
      output.putStrLn ((funcForPC table key.toNat!).getD "none")
    | _ => throw (IO.userError s!"bad fixture row: {row}")
