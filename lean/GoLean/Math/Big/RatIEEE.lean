import GoLean.Math.Big.FloatIEEE
import GoLean.Go.Constant.MakeFloat64

namespace GoLean.Math.Big.RatIEEE

open GoLean.Math.Big.FloatState (State)

structure Ratio where
  numerator : Int
  denominator : Nat

/-- Source-shaped quotient conversion from Go 1.27.0 math/big/rat.go:77–264.
    The exactness flag follows the quotient and sticky-bit stage. -/
private def quotient (n d fraction : Nat) (emin : Int) (pack : State → Nat × Int) (inf : Nat) :
    Nat × Bool :=
  if n == 0 then (0, true) else
    let p := fraction+1
    let withRound := p+1
    let guess := Int.ofNat n.log2 - Int.ofNat d.log2
    let scale := Int.ofNat withRound - guess
    let a := n * 2 ^ scale.toNat
    let b := d * 2 ^ (-scale).toNat
    let q := a / b
    let wide := q ≥ 2^withRound
    let exp := guess + if wide then 1 else 0
    let r := a % b != 0 || (wide && q%2 == 1)
    let q := if wide then q/2 else q
    let denormal := emin-Int.ofNat fraction ≤ exp && exp ≤ emin
    let shift := if denormal then (emin-exp+1).toNat else 0
    let discarded := 2^shift
    let sticky := r || q%discarded != 0
    let u := q/discarded
    let e := if denormal then emin+1 else exp
    let up := u%2 == 1 && (sticky || u/2%2 == 1)
    let mantissa := (u + (if up then 1 else 0))/2
    let magnitude := if mantissa == 0 then .zero else .finite mantissa (e-Int.ofNat p)
    let bits := (pack ⟨magnitude,false,p,0,0⟩).1
    (bits, !sticky && u%2 == 0 && bits != inf)

def quotToFloat32 (n d : Nat) : Nat × Bool :=
  quotient n d 23 (-126) GoLean.Math.Big.FloatIEEE.float32 0x7f800000

def quotToFloat64 (n d : Nat) : Nat × Bool :=
  quotient n d 52 (-1022) GoLean.Math.Big.FloatIEEE.float64 0x7ff0000000000000

def ratFloat32 (x : Ratio) : Nat × Bool :=
  let (bits, exact) := quotToFloat32 x.numerator.natAbs x.denominator
  (bits + (if x.numerator < 0 then 2^31 else 0), exact)

def ratFloat64 (x : Ratio) : Nat × Bool :=
  let (bits, exact) := quotToFloat64 x.numerator.natAbs x.denominator
  (bits + (if x.numerator < 0 then 2^63 else 0), exact)

def ratSetFloat64 (z : Ratio) (v : BitVec 64) : Bool × Ratio :=
  match GoLean.Go.Constant.makeFloat64 v with
  | none => (false,z)
  | some r => (true,⟨r.n,r.d⟩)

theorem quotToFloat32_zero (d : Nat) : quotToFloat32 0 d = (0,true) := rfl
theorem quotToFloat64_zero (d : Nat) : quotToFloat64 0 d = (0,true) := rfl
theorem ratFloat32_zero (d : Nat) : ratFloat32 ⟨0,d⟩ = (0,true) := rfl
theorem ratFloat64_zero (d : Nat) : ratFloat64 ⟨0,d⟩ = (0,true) := rfl
theorem ratSetFloat64_inf (z : Ratio) : ratSetFloat64 z 0x7ff0000000000000 = (false,z) := rfl

end GoLean.Math.Big.RatIEEE
