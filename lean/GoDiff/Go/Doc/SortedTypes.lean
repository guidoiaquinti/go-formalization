import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.SortedTypes

open GoLean.Go.Doc

private def bytes (data : List Int) : IO (List Nat) :=
  return (← data.mapM (wordInput 8)).map BitVec.toNat

private def readValue (row : List Int) : IO (Option SortedValueCell) := do
  if row == [0] then return none
  let id :: token :: order :: kind :: name := row | throw (IO.userError "incomplete value")
  let name ← bytes name
  let decl := if kind == 0 then none
    else some ⟨token, if kind == 1 then [.value [some name]] else
      if kind == 2 then [.other, .nilValue] else [.value []]⟩
  return some ⟨id.toNat, decl, order⟩

private def readFunc (row : List Int) : IO (Option SortedFuncEntry) := do
  if row == [0] then return none
  let id :: level :: decl :: size :: name := row | throw (IO.userError "incomplete function")
  if size < 0 || name.length < size.toNat then throw (IO.userError "bad name size")
  return some ⟨id.toNat, ← bytes (name.take size.toNat),
    (← bytes (name.drop size.toNat)).map UInt8.ofNat, level, decl == 1⟩

private def entry (raw : List Int) : IO (Option NamedTypeEntry) := do
  if raw == [0] then return none
  let [metadata, values, funcs, methods] := raw.splitOn (-8) | throw (IO.userError "missing member lists")
  let id :: decl :: size :: text := metadata | throw (IO.userError "missing type metadata")
  if size < 0 || text.length < size.toNat then throw (IO.userError "bad type name size")
  return some ⟨id.toNat, ← bytes (text.drop size.toNat), ← bytes (text.take size.toNat),
    if decl == 0 then none else some id.toNat,
    ← ((values.splitOn (-7)).drop 1).mapM readValue,
    ← ((funcs.splitOn (-7)).drop 1).mapM readFunc,
    ← ((methods.splitOn (-7)).drop 1).mapM readFunc⟩

private def showNatList (xs : List Nat) : String :=
  String.intercalate "," (xs.map toString)

private def valuesWire (group : SortedValueSlice) : String :=
  s!"{group.capacity}:" ++ showNatList (group.values.map SortedValueCell.identity)

private def funcsWire (group : Nat × List SortedFuncEntry) : IO String := do
  if !(group.2.zip group.2.tail).all (fun (a, b) => decide (a.name ≤ b.name)) then
    throw (IO.userError "function names not sorted")
  return s!"{group.1}:" ++ showNatList ((group.2.map SortedFuncEntry.identity).mergeSort (· ≤ ·))

private def typeWire (entry : SortedTypeEntry) : IO String := do
  let funcs ← funcsWire entry.funcs
  let methods ← funcsWire entry.methods
  return String.intercalate ";" [
    s!"{entry.identity}:{entry.declIdentity.getD 0}:{showNatList entry.name}:{showNatList entry.doc}",
    valuesWire entry.consts, valuesWire entry.vars, funcs, methods]

def main : IO Unit := runTuple fun row => do
  let [width, allMethods] :: raw := row.splitOn (-9) | throw (IO.userError "missing sort mode")
  let entries ← raw.mapM entry
  match sortedTypes width.toNat entries (allMethods == 1) with
  | .error () => return "panic"
  | .ok sorted =>
    if !(sorted.values.zip sorted.values.tail).all (fun (a, b) => decide (a.name ≤ b.name)) then
      throw (IO.userError "type names not sorted")
    let ordered := sorted.values.mergeSort (fun a b => decide (a.identity ≤ b.identity))
    return s!"{sorted.capacity}@" ++ String.intercalate "|" (← ordered.mapM typeWire)
