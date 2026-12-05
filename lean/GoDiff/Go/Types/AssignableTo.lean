import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.AssignableTo

open GoLean.Go.Types.AssignableTo

private def decode : List Int → IO View
  | [valid, identity, underlying, named, untyped, shape, a, b, methods] => do
    let list (x : Int) := if x = 0 then [] else [x.toNat]
    let kind := match shape with
      | 1 => Shape.nilable
      | 2 => Shape.channel a.toNat b.toNat
      | 3 => Shape.interfaceType (list a)
      | _ => Shape.scalar a.toNat
    return ⟨valid == 1, identity.toNat, underlying.toNat, named == 1,
      untyped.toNat, kind, list methods⟩
  | _ => throw (IO.userError "expected a type view")

def main : IO Unit := runTuple fun row => do
  let source ← decode (row.take 9)
  let target ← decode (row.drop 9)
  return toString (assignableTo source target)
