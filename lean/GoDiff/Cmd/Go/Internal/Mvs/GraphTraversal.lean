import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Go.Internal.Mvs.GraphTraversal

open GoLean.Cmd.Go.Internal.Mvs

private def moduleOf (id : Int) : Mod := ⟨id.toNat / 3, id.toNat % 3⟩
private def idOf (m : Mod) : Nat := m.path * 3 + m.version
private def cmp : Compare := fun _ a b => (a : Int) - b

private def fill (g : GraphState) : List Int → Nat → IO GraphState
  | [], _ => pure g
  | parent :: count :: rest, fuel+1 =>
    let children := (rest.take count.toNat).map moduleOf
    let (status, next) := graphRequire cmp g (moduleOf parent) (some children)
    if status != "ok" then throw (IO.userError s!"graph setup failed: {status}")
    else fill next (rest.drop count.toNat) fuel
  | _, _ => throw (IO.userError "incomplete graph")

private def showMods (mods : List Mod) : String :=
  "[" ++ String.intercalate "," (mods.map (toString ∘ idOf)) ++ "]"

def main : IO Unit := runTuple fun row => do
  let mask :: rootCount :: rest := row | throw (IO.userError "expected predicate and roots")
  let roots := (rest.take rootCount.toNat).map moduleOf
  let g ← fill (newGraph cmp (some roots)) (rest.drop rootCount.toNat) row.length
  let build := graphBuildList g
  let walk := graphWalkBreadthFirst g
  let (tested, path) := graphFindPath g (fun m => mask.toNat.testBit (idOf m))
  let pathText := match path with | none => "-" | some p => showMods p
  let buildText := if build.isEmpty then "-" else showMods build
  return s!"{buildText} {showMods walk} {showMods tested} {pathText}"
