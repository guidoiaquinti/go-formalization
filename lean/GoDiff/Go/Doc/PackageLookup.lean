import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.PackageLookup

open GoLean.Go.Doc

private def field (row : List Int) : IO (RawName × List Int) := do
  let len :: tail := row | throw (IO.userError "missing name length")
  if len < 0 || tail.length < len.toNat then throw (IO.userError "invalid name length")
  let bytes ← (tail.take len.toNat).mapM fun byte => return (← wordInput 8 byte).toNat.toUInt8
  return (bytes, tail.drop len.toNat)

private def importEntries : Nat → List Int → IO (List (RawName × RawName) × List Int)
  | 0, row => pure ([], row)
  | count + 1, row => do
    let (key, row) ← field row
    let (value, row) ← field row
    let (entries, row) ← importEntries count row
    return ((key, value) :: entries, row)

private def symbolEntries : Nat → List Int → IO (List (RawName × Bool) × List Int)
  | 0, row => pure ([], row)
  | count + 1, row => do
    let (key, row) ← field row
    let value :: row := row | throw (IO.userError "missing symbol flag")
    let (entries, row) ← symbolEntries count row
    return ((key, value != 0) :: entries, row)

private def wire (result : Option (RawName × Bool)) : String :=
  match result with
  | none => "panic"
  | some (bytes, present) =>
    s!"{present}:" ++ String.intercalate "," (bytes.map fun b => toString b.toNat)

def main : IO Unit := runTuple fun row => do
  let present :: imports :: symbols :: row := row |
    throw (IO.userError "expected receiver flag and map sizes")
  let (self, row) ← field row
  let (query, row) ← field row
  let (recv, row) ← field row
  let (sym, row) ← field row
  let (importMap, row) ← importEntries imports.toNat row
  let (symbolMap, row) ← symbolEntries symbols.toNat row
  if !row.isEmpty then throw (IO.userError "unexpected extra field")
  let receiver := if present == 0 then none else some (LookupPackageState.mk self importMap symbolMap)
  return wire (lookupPackage receiver query) ++ " | " ++
    (lookupSym receiver recv sym).elim "panic" toString
