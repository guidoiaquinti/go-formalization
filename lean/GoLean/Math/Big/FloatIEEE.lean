import GoLean.Math.Big.FloatState

namespace GoLean.Math.Big.FloatIEEE

open GoLean.Math.Big.FloatState (State)

private def accuracy (negative up : Bool) : Int :=
  if negative != up then 1 else -1

/-- Quantize the positive magnitude to the nearest integer multiple of
    2^quantum with ties to an even coefficient. -/
private def quantize (sig : Nat) (offset quantum : Int) : Nat × Bool × Bool :=
  let shift := offset - quantum
  if shift ≥ 0 then (sig * 2 ^ shift.toNat, false, false)
  else
    let divisor := 2 ^ (-shift).toNat
    let q := sig / divisor
    let r := sig % divisor
    let up := 2*r > divisor || (2*r == divisor && q % 2 == 1)
    (q + (if up then 1 else 0), r != 0, up)

/-- IEEE packing for Go 1.27.0 math/big/float.go:842–1080. -/
private def convert (x : State) (fraction signBit infBits : Nat) (bias : Int) : Nat × Int :=
  let sign := if x.negative then 2^signBit else 0
  match x.magnitude with
  | .zero => (sign, 0)
  | .infinity => (sign+infBits, 0)
  | .finite sig offset =>
    let exp := Int.ofNat sig.log2 + offset
    let minExp := 1-bias
    let minQuantum := minExp - Int.ofNat fraction
    if exp < minQuantum-1 then (sign, accuracy x.negative false)
    else if exp > bias then (sign+infBits, accuracy x.negative true)
    else
      let (q, changed, up) := quantize sig offset (max minQuantum (exp-Int.ofNat fraction))
      let acc := if changed then accuracy x.negative up else 0
      if exp < minExp then (sign+q, acc)
      else
        let carry := q ≥ 2^(fraction+1)
        let e := exp + if carry then 1 else 0
        if e > bias then (sign+infBits, accuracy x.negative true)
        else
          let mant := if carry then q/2 else q
          (sign + (e+bias).toNat * 2^fraction + (mant-2^fraction), acc)

def float32 (x : State) : Nat × Int := convert x 23 31 0x7f800000 127
def float64 (x : State) : Nat × Int := convert x 52 63 0x7ff0000000000000 1023

theorem float32_negative_zero (p m : Nat) (a : Int) :
    float32 ⟨.zero, true, p, m, a⟩ = (2147483648, 0) := rfl

theorem float64_negative_inf (p m : Nat) (a : Int) :
    (float64 ⟨.infinity, true, p, m, a⟩).2 = 0 := rfl

end GoLean.Math.Big.FloatIEEE
