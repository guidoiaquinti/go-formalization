import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.PackageFilter

open GoLean.Go.Doc

private def profile (encoded : Int) : MatchFieldName :=
  let raw := encoded.toNat
  ⟨[raw], if raw % 3 == 2 then none else some (raw % 3 == 1)⟩

private def group (raw : List Int) : IO (Nat × Option (List Int)) :=
  match raw with
  | [-2] => pure (0, none)
  | length :: cells => pure (length.toNat, some cells)
  | _ => throw (IO.userError "missing slice length")

private def values (raw : List Int) : IO FilterValueView := do
  let (len, cells) ← group raw
  return ⟨len, cells.map fun cells => cells.zipIdx.map fun (name, id) =>
    if name < 0 then none else
      let p := profile name
      some ⟨id + 1, [some ⟨p.bytes, p.reply⟩]⟩⟩

private def funcs (raw : List Int) : IO FilterFuncView := do
  let (len, cells) ← group raw
  return ⟨len, cells.map fun cells => cells.zipIdx.map fun (name, id) =>
    if name < 0 then none else
      let p := profile name
      some ⟨id + 1, p.bytes, p.reply⟩⟩

private def types (row : List Int) : IO FilterTypeView := do
  if row == [-2] then return ⟨0, none⟩
  let [length] :: raw := row.splitOn (-5) | throw (IO.userError "invalid type slice")
  let cells ← raw.zipIdx.mapM fun (type, id) => do
    if type == [-1] then return none
    let [[decl], c, v, f, m] := type.splitOn (-4) | throw (IO.userError "invalid type cell")
    let declaration := if decl < 0 then none else some [.value (some [some (profile decl)])]
    return some ⟨id + 1, declaration, ← values c, ← values v, ← funcs f, ← funcs m⟩
  return ⟨length.toNat, some cells⟩

private def outputSlice (slice : PackageFilterSlice) : String :=
  let backing := slice.identities.map (fun cells =>
    String.intercalate "," (cells.map fun cell => toString (cell.getD 0))) |>.getD "nil"
  s!"{slice.length}:{backing}"

private def member (cell : FilterTypeCell) : String :=
  let c := cell.consts
  let v := cell.vars
  let f := cell.funcs
  let m := cell.methods
  String.intercalate ";" [
    outputSlice ⟨c.length, c.backing.map (·.map (Option.map FilterValueCell.identity))⟩,
    outputSlice ⟨v.length, v.backing.map (·.map (Option.map FilterValueCell.identity))⟩,
    outputSlice ⟨f.length, f.backing.map (·.map (Option.map FilterFuncCell.identity))⟩,
    outputSlice ⟨m.length, m.backing.map (·.map (Option.map FilterFuncCell.identity))⟩]

private def readInput (present : Int) (c v t f : List Int) : IO (Option PackageFilterInput) := do
  if present == 0 then return none
  let input : PackageFilterInput := ⟨← values c, ← values v, ← types t, ← funcs f, [100, 111, 99]⟩
  return some input

def main : IO Unit := runTuple fun row => do
  let [present, callback] :: c :: v :: t :: f :: [] := row.splitOn (-6) |
    throw (IO.userError "invalid Package.Filter profile")
  let input ← readInput present c v t f
  let result := packageFilter input (callback == 1)
  let calls := String.intercalate "," (result.calls.map fun bytes => toString (bytes.headD 0))
  let status := if result.panicked then "panic" else "ok"
  return match result.state with
    | none => status ++ "@nil@" ++ calls
    | some state =>
      let groups := String.intercalate ";" ([state.consts, state.vars, state.types, state.funcs].map outputSlice)
      let nested := String.intercalate "|" (state.members.map fun cell => cell.map member |>.getD "nil")
      status ++ "@" ++ groups ++ "@" ++ nested ++ "@" ++
        (if state.doc.isEmpty then "empty" else "doc") ++ "@" ++ calls
