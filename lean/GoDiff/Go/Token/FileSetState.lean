import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FileSetState

open GoLean.Go.Token

private def entry (id : Nat) : FileSetStateEntry :=
  let size : Int := if id == 1 then 0 else 4
  let lines := if id == 1 then none else if id == 2 then some [] else some [0, 2]
  let info := if id == 1 then none else if id == 2 then some [] else some [(1, "alt", 50, 7)]
  ⟨id, s!"f{id}", id * 10, size, lines, info⟩

private def entries (mask : Nat) : List FileSetStateEntry :=
  ([1, 2, 3].filter fun id => mask.testBit (id - 1)).map entry

private def slice {α : Type} (values : Option (List α)) (render : α → String) :=
  match values with
  | none => "-"
  | some xs => "[" ++ String.intercalate "," (xs.map render) ++ "]"

private def serialize (files : List FileSetStateEntry) : String :=
  String.intercalate ";" (files.map fun f =>
    s!"{f.name},{f.base},{f.size},{slice f.lines toString},{slice f.info (fun (offset,name,line,column) => s!"{offset}:{name}:{line}:{column}")}")

private def wire (state : FileSetState) : String :=
  let cached := state.cache.map (·.id) |>.getD 0
  s!"{state.base} {cached} ({serialize state.files})"

def main : IO Unit := runTuple fun row => do
  let [op, mask, cache, a, b, c] := row | throw (IO.userError "expected six integers")
  let files := entries mask.toNat
  let base := ((files.getLast?.map fun f => f.base + f.size + 1).getD 1)
  let state : FileSetState := ⟨base, files, files.find? (fun f => f.id == cache.toNat)⟩
  if op = 0 then
    let extra := ([a,b,c].filter (· != 0)).map (fun n => entry n.toNat)
    return wire (fileSetAddExistingFiles state extra)
  if op = 1 then
    let decoded := if b == 1 then .error "callback" else .ok (c, entries a.toNat)
    return match fileSetRead state decoded with
      | .error problem => s!"{problem} {wire state}"
      | .ok next => s!"ok {wire next}"
  if op = 2 then
    let encoded := fileSetWrite state fun (snapshotBase, snapshotFiles) =>
      let outcome := if a == 1 then "callback" else "ok"
      s!"{outcome} {snapshotBase} ({serialize snapshotFiles})"
    return s!"{encoded} {wire state}"
  let (found, next) := fileSetFilePrivate state a
  return s!"{(found.map (·.id)).getD 0} {wire next}"
