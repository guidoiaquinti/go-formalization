import GoLean.Archive.Tar.GNUSparsePAX

open GoLean.Archive.Tar

private def render (result : Except String (Option (List SparseEntry))) : String :=
  match result with
  | .error err => err
  | .ok none => "none"
  | .ok (some entries) => "ok:" ++ String.intercalate "," (entries.map fun e => s!"{e.offset}:{e.length}")

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let [width, major, minor, name, size, realSize, count, map, data, length] :=
      (row.dropEnd 1).toString.splitOn "\t" | throw (IO.userError "expected sparse map case")
    let width := width.toNat?.getD 64
    let data := (data.replace "|" "\n").toUTF8.data.toList.map UInt8.toNat
    let input := (data ++ List.replicate (length.toNat?.getD 0) 0).take (length.toNat?.getD 0)
    let (direct, directOffset) := readGNUSparseMap1x0 width input
    let pax : SparsePAX := ⟨major, minor, name, size, realSize, count, map⟩
    let (result, offset, header) := readGNUSparsePAXHeaders width pax ⟨"original", 7, 6⟩ input
    stdout.putStrLn s!"{render (direct.map some)}|{directOffset}|{render result}|{offset}|{header.name}|{header.size}|{header.format}"
