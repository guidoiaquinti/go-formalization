import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.FilterParamList

open GoLean.Go.Doc

private structure ParamWorld where
  first : Bool
  second : Bool
  remembered : List Nat

private def fixtureFilter : FilterParameterType ParamWorld := fun receiver parent typ world =>
  if parent.isSome then (true, world) else
  match typ with
  | 1 | 7 => (false, {world with first := true})
  | 2 => (false, {world with second := true})
  | 3 | 4 =>
    if receiver then (false, {world with remembered := world.remembered ++ [typ]}) else (true, world)
  | 5 => (true, world)
  | 8 =>
    let next := {world with second := true}
    if receiver then (false, {next with remembered := next.remembered ++ [3]}) else (true, next)
  | _ => (false, world)

def main : IO Unit := runTuple fun row => do
  let receiver :: present :: length :: initial :: tail := row |
    throw (IO.userError "incomplete filterParamList fixture")
  let fields := if present == 0 then none else
    some ((tail.take length.toNat).map fun id => if id < 0 then none else some id.toNat)
  let world : ParamWorld := ⟨false, false, if initial == 1 then [4] else []⟩
  let result := filterParamList (receiver == 1) fields world fixtureFilter
  let remembered := String.intercalate "," (result.state.remembered.map toString)
  return s!"{if result.panicked then "panic" else "ok"}:{if result.state.first then 1 else 0}:{if result.state.second then 1 else 0}:{remembered}"
