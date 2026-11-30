import GoLean.Math.Big.FloatConstruct
import GoLean.Math.Big.FloatArith

namespace GoLean.Math.Big.FloatPow5

open FloatState (State)
open FloatConstruct (setUint64)

private def multiply (z x y : State) : State := (FloatArith.mul z x y).state

private def loop : Nat → Nat → State → State → State
  | 0, _, z, _ => z
  | fuel+1, n, z, factor =>
    if n == 0 then z
    else loop fuel (n/2) (if n % 2 == 1 then multiply z z factor else z)
      (multiply factor factor factor)

/-- Go 1.27.0 math/big/floatconv.go:156–212. The receiver is rounded
    at every multiplication. Squared factors use 64 more bits and the
    default nearest-even mode. -/
def pow5 (z : State) (n : Nat) : State :=
  let table := setUint64 z (BitVec.ofNat 64 (5^min n 27))
  if n <= 27 then table
  else
    let tail := n-27
    let factor := setUint64 ⟨.zero,false,table.precision+64,0,0⟩ (BitVec.ofNat 64 5)
    loop (tail.log2+1) tail table factor

theorem pow5_zero (z : State) : pow5 z 0 = setUint64 z 1 := rfl
theorem pow5_table_end (z : State) : pow5 z 27 = setUint64 z 7450580596923828125 := rfl

end GoLean.Math.Big.FloatPow5
