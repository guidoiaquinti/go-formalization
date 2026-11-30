import GoLean.Go.Constant.Make
import GoLean.Math.Big.FloatBinaryFormat
import GoLean.Math.Big.RatIEEE

namespace GoLean.Go.Constant

open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big

inductive FloatObserverInput where
  | small (word : BitVec 64)
  | wide (integer : Int)
  | rational (terms : FractionTerms)
  | floating (state : State)
  | unknown
  | unsupported (display : String)

private def finiteTerms (terms : FractionTerms) : State :=
  let magnitude := if terms.n == 0 then .zero
    else .finite terms.n.natAbs (-Int.ofNat terms.d.log2)
  ⟨magnitude, terms.n < 0, 512, 0, 0⟩

private def observeFloat (fromFloat : State → Nat × Int) (fromRat : RatIEEE.Ratio → Nat × Bool)
    (saturates : Bool) : FloatObserverInput → Except String (Nat × Bool)
  | .small word =>
    let n := word.toInt
    let (bits, acc) := fromFloat (finiteTerms ⟨n, 1⟩)
    let maxInt64 := 9223372036854775807
    -- On arm64, converting the rounded positive 2^63 back to int64 saturates.
    .ok (bits, acc == 0 || (saturates && n == maxInt64))
  | .wide n =>
    let (bits, acc) := fromFloat (finiteTerms (roundedRat512 ⟨n, 1⟩))
    .ok (bits, acc == 0)
  | .rational r => .ok (fromRat ⟨r.n, r.d⟩)
  | .floating x =>
    let (bits, acc) := fromFloat x
    .ok (bits, acc == 0)
  | .unknown => .ok (0, false)
  | .unsupported display => .error (display ++ " not a Float")

/-- Go 1.27.0 src/go/constant/value.go:535–553. Returns the IEEE bits and exactness. -/
def float32Val (saturates : Bool) (input : FloatObserverInput) : Except String (Nat × Bool) :=
  observeFloat FloatIEEE.float32 RatIEEE.ratFloat32 saturates input

/-- Go 1.27.0 src/go/constant/value.go:560–578. Returns the IEEE bits and exactness. -/
def float64Val (saturates : Bool) (input : FloatObserverInput) : Except String (Nat × Bool) :=
  observeFloat FloatIEEE.float64 RatIEEE.ratFloat64 saturates input

/-- Go 1.27.0 src/go/constant/value.go:258 delegates to big.Float.Text('p', 0). -/
def floatExactString (value : State) : List UInt8 :=
  FloatBinaryFormat.text value .fractionHex 0

theorem float32Val_unknown (saturates : Bool) :
    float32Val saturates .unknown = .ok (0, false) := rfl

theorem float64Val_unsupported (saturates : Bool) (display : String) :
    float64Val saturates (.unsupported display) = .error (display ++ " not a Float") := rfl

theorem floatExactString_negativeZero (p m : Nat) (a : Int) :
    floatExactString ⟨.zero, true, p, m, a⟩ = [45, 48] := rfl

end GoLean.Go.Constant
