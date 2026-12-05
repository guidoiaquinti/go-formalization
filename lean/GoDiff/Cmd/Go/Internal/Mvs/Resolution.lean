import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Go.Internal.Mvs.Resolution

open GoLean.Cmd.Go.Internal.Mvs

private def modOf (id : Int) : Mod := ⟨id.toNat / 5, id.toNat % 5⟩
private def idOf (m : Mod) : Nat := m.path * 5 + m.version
private def compare : Compare := fun _ a b => (a : Int) - b

private structure Profile where
  node : Mod
  deps : List Mod
  requiredError : Nat
  upgradeTo : Mod
  upgradeError : Nat
  prev : Mod
  previousError : Nat

private def decode : List Int → Nat → IO (List Profile)
  | [], _ => pure []
  | id :: count :: reqErr :: upTo :: upErr :: prevTo :: prevErr :: rest, fuel+1 => do
    let current := Profile.mk (modOf id) ((rest.take count.toNat).map modOf)
      reqErr.toNat (modOf upTo) upErr.toNat (modOf prevTo) prevErr.toNat
    return current :: (← decode (rest.drop count.toNat) fuel)
  | _, _ => throw (IO.userError "incomplete resolver profile")

private def showResult (result : Except ResolutionError (List Mod)) : String :=
  match result with
  | .ok modules => "[" ++ String.intercalate "," (modules.map (toString ∘ idOf)) ++ "]"
  | .error problem =>
    let path := problem.stack.map fun (m, up) => s!"{idOf m}:{if up then 1 else 0}"
    s!"error {problem.cause} [{String.intercalate "," path}]"

def main : IO Unit := runTuple fun row => do
  let op :: targetCount :: choiceCount :: tail := row | throw (IO.userError "expected operation")
  let targets := (tail.take targetCount.toNat).map modOf
  let target := targets.headD ⟨0, 3⟩
  let rest := tail.drop targetCount.toNat
  let choices := rest.take choiceCount.toNat
  let entries ← decode (rest.drop choiceCount.toNat) row.length
  let lookup (m : Mod) := entries.find? fun p => p.node == m
  let reqs : Requirements :=
    ⟨compare, fun m => ((lookup m).map fun p => (p.deps, p.requiredError)).getD ([], 0),
      fun m => ((lookup m).map fun p => (p.upgradeTo, p.upgradeError)).getD (m, 0),
      fun m => ((lookup m).map fun p => (p.prev, p.previousError)).getD (⟨m.path, 0⟩, 0), 20⟩
  let result := if op = 0 then publicBuildList targets reqs
    else if op = 1 then buildList targets reqs reqs.upgrade
    else if op = 2 then upgradeAll target reqs
    else if op = 3 then upgrade target reqs (choices.map modOf)
    else if op = 4 then req target (choices.map Int.toNat) reqs
    else downgrade target reqs (choices.map modOf)
  return showResult result
