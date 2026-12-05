import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Go.Internal.Mvs.GraphState

open GoLean.Cmd.Go.Internal.Mvs

private def moduleOf (id : Nat) : Mod := ⟨id / 3, id % 3⟩
private def idOf (m : Mod) : Nat := m.path * 3 + m.version

private def modList (count a b : Int) : Option (List Mod) :=
  if count < 0 then none
  else some (([a,b].take count.toNat).map (moduleOf ∘ Int.toNat))

private def showMods (mods : Option (List Mod)) : String :=
  match mods with
  | none => "-"
  | some values => "[" ++ String.intercalate "," (values.map (toString ∘ idOf)) ++ "]"

private def describe (g : GraphState) : String :=
  let selected := String.intercalate "," ((List.range 4).map (toString ∘ graphSelected g))
  let requirements := (List.range 9).map fun id =>
    let (reqs, ok) := graphRequiredBy g (moduleOf id)
    if ok then showMods reqs else "?"
  let compared := g.compared.map fun (p,a,b) => s!"{p}:{a}:{b}"
  s!"{showMods g.roots}/{selected}/{String.intercalate "," requirements}/{String.intercalate "," compared}"

private def comparison (mode : Int) (path a b : Nat) : Int :=
  let rank (v : Nat) : Nat :=
    if v = 0 then 0 else if mode = 1 && path = 1 then 3-v
    else if mode = 2 && path = 2 then 1 else v
  (rank a : Int) - rank b

def main : IO Unit := runTuple fun row => do
  let [mode, rn, r1, r2, m1, n1, a1, b1, m2, n2, a2, b2, m3, n3, a3, b3] := row
    | throw (IO.userError "expected comparator, roots, and three requirements")
  let cmp := comparison mode
  let mut graph := newGraph cmp (modList rn r1 r2)
  let mut stages := [describe graph]
  for (m,n,a,b) in [(m1,n1,a1,b1), (m2,n2,a2,b2), (m3,n3,a3,b3)] do
    let (outcome, next) := graphRequire cmp {graph with compared := []} (moduleOf m.toNat) (modList n a b)
    graph := next
    stages := stages ++ [s!"{outcome}:{describe graph}"]
  return String.intercalate ";" stages
