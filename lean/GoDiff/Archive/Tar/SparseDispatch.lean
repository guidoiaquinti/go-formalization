import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.SparseDispatch

open GoLean.Archive.Tar

private def pairs : List Int → List SparseEntry
  | off :: len :: rest => ⟨off, len⟩ :: pairs rest
  | _ => []

private def slotBytes (count : Nat) (entries : List SparseEntry) : List Nat :=
  let encoded := (entries.take count).flatMap fun entry =>
    (formatNumeric 64 12 entry.offset).bytes ++ (formatNumeric 64 12 entry.length).bytes
  encoded ++ List.replicate (24 * count - encoded.length) 0

private def render (result : Except String (Option (List SparseEntry))) : String :=
  match result with
  | .error msg => msg
  | .ok none => "none"
  | .ok (some entries) => "ok:" ++ String.intercalate "," (entries.map fun e => s!"{e.offset}:{e.length}")

def main : IO Unit := runTuple fun row => do
  let mode :: size :: raw := row | throw (IO.userError "expected sparse mode and size")
  let entries := pairs raw
  let header : SparseHeader := ⟨"original", 7, 14⟩
  let direct := mode < 5 || mode == 8
  let (result, offset, header) :=
    if direct then
      let rawSize := if mode == 2 then [120] else (formatNumeric 64 12 size).bytes
      let slots := slotBytes 4 (if mode == 8 then [] else entries)
      let slots := if mode == 4 then 120 :: slots.drop 1 else slots
      let sparse := slots ++ [if mode == 3 || mode == 8 then 1 else 0]
      let input := if mode == 8 then slotBytes 21 entries ++ List.replicate 8 0
        else if mode == 3 then [0] else []
      let (result, offset, header) := readOldGNUSparseMap (mode != 1) rawSize sparse input header
      (result.map some, offset, header)
    else
      let map := String.intercalate "," (entries.flatMap fun e => [toString e.offset, toString e.length])
      let pax : SparsePAX := if mode == 6 then ⟨"2", "0", "", "", "", "", ""⟩
        else ⟨"0", "1", "renamed", toString size, "", toString entries.length, map⟩
      readGNUSparsePAXHeaders 64 pax header []
  let handled := handleSparseFile (mode == 7) header.size result
  return s!"{if direct then render result else "-"}|{render handled}|{offset}|{header.name}|{header.size}|{header.format}"
