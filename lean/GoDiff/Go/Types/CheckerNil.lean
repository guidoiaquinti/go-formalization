import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerNil

open GoLean.Go.Types.CheckerNil

private def decodeScopes : Nat → List Int → List Binding → Option (List (List Binding))
  | _, [], [] => some []
  | fuel + 1, -1 :: rest, current => do
    let tail ← decodeScopes fuel rest []
    return current.reverse :: tail
  | fuel + 1, name :: p :: kind :: rest, current =>
    decodeScopes fuel rest
      (⟨name.toNat, p.toNat, if kind == 1 then .predeclaredNil else .ordinary⟩ :: current)
  | _, _, _ => none

def main : IO Unit := runTuple fun row => do
  let name :: depth :: position :: rest := row | throw (IO.userError "incomplete nil profile")
  let some scopes := decodeScopes rest.length rest [] | throw (IO.userError "invalid scope profile")
  let e := if name < 0 then Expression.other else .identifier name.toNat
  let pos := if position < 0 then none else some position.toNat
  return toString (checkerIsNil (parentheses depth.toNat e) pos scopes)
