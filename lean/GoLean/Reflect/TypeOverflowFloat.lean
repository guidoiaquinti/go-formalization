import Init.Data.BitVec.Lemmas
import Init.Omega

namespace GoLean.Reflect.TypeOverflowFloat

inductive Descriptor where
  | float32
  | float64
  | other (name : String)

/-- Go 1.27.0, src/reflect/type.go:871–880 and value.go:1998–2003.
Binary64 magnitude encodings order all nonnegative finite values.
The adjacent encodings after MaxFloat64 are nonfinite and never overflow. -/
def typeOverflowFloat (descriptor : Descriptor) (word : BitVec 64) : Except String Bool :=
  match descriptor with
  | .float32 =>
    let magnitude := word.toNat % 2^63
    .ok (decide (0x47efffffe0000000 < magnitude ∧ magnitude ≤ 0x7fefffffffffffff))
  | .float64 => .ok false
  | .other name => .error ("reflect: OverflowFloat of non-float type " ++ name)

theorem typeOverflowFloat_narrow (word : BitVec 64) :
    typeOverflowFloat .float32 word = .ok true ↔
      let magnitude := (word.setWidth 63).toNat
      let exponent := magnitude / 2^52
      let fraction := magnitude % 2^52
      exponent < 2047 ∧
        (1150 < exponent ∨ (exponent = 1150 ∧ 2^52 - 2^29 < fraction)) := by
  simp only [typeOverflowFloat, Except.ok.injEq, decide_eq_true_eq, BitVec.toNat_setWidth]
  generalize word.toNat % 2^63 = magnitude
  have split := Nat.mod_add_div magnitude (2^52)
  have bound := Nat.mod_lt magnitude (Nat.two_pow_pos 52)
  simp only [Nat.reducePow, Nat.reduceSub] at *
  omega

theorem typeOverflowFloat_wide (word : BitVec 64) :
    typeOverflowFloat .float64 word = .ok false := rfl

theorem typeOverflowFloat_rejects (name : String) (word : BitVec 64) :
    typeOverflowFloat (.other name) word = .error ("reflect: OverflowFloat of non-float type " ++ name) := rfl

end GoLean.Reflect.TypeOverflowFloat
