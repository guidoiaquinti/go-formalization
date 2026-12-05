import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerAssignmentLists

open GoLean.Go.Types.CheckerAssignmentLists

def main : IO Unit := runTuple fun row => do
  match row with
    | [0, target, n] => pure (checkerAssignment target.toNat n)
    | [1, target, kind] => pure (checkerAssignmentOther target.toNat kind.toNat)
    | [2, lhs, rhs] => pure (checkerAssignVars lhs.toNat rhs.toNat)
    | [3, src, dst] => pure (toString (checkerAssertableTo
        (src == 1 || src == 3) (src == 2 || src == 3) (dst == 3) (dst == 0 || dst == 1) (dst == 1)))
    | _ => throw (IO.userError "incomplete checker assignment list profile")
