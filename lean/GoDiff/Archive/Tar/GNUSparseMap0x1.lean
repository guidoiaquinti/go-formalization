import GoLean.Archive.Tar.GNUSparseMap0x1

open GoLean.Archive.Tar

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let [width, count, map] := (row.dropEnd 1).toString.splitOn "\t"
      | throw (IO.userError "expected native width, count and map")
    let result := match readGNUSparseMap0x1 (width.toNat?.getD 64) count map with
      | .error err => err
      | .ok entries => "ok|" ++ String.intercalate "," (entries.map fun e => s!"{e.offset}:{e.length}")
    stdout.putStrLn result
