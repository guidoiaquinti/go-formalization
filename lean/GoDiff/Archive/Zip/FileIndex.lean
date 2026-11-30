import GoLean.Archive.Zip.FileIndex
import GoDiff.Math.Bits.Tuple

open GoLean.Archive.Zip

private def decode : List Int → List EntryName
  | [] => []
  | count :: rest =>
    (rest.take count.toNat).map (BitVec.ofInt 8) :: decode (rest.drop count.toNat)
termination_by raw => raw.length
decreasing_by simp; omega

private def wire (name : EntryName) : String :=
  String.intercalate "," (name.map fun b => toString b.toNat)

private def boolDigit (flag : Bool) : Nat := if flag then 1 else 0

def main : IO Unit := runTuple fun row => do
  let raw :: names := decode row | throw (IO.userError "expected indexed name")
  let entries := initFileList names
  let index := entries.map (·.name)
  let normalized := wire (toValidName raw)
  let table := String.intercalate ";" (entries.map fun e =>
    s!"{wire e.name}:{(e.file.map toString).getD "-"}:{boolDigit e.isDir}:{boolDigit e.duplicate}")
  let lookup := match openLookup index raw with
    | .root => "root"
    | .missing => "-"
    | .position i => toString i
  let (first, past) := openReadDir index raw
  return s!"{normalized}|{table}|{lookup}|{first}:{past}"
