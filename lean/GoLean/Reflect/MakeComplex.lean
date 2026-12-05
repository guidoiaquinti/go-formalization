import GoLean.Reflect.MakeFloat

namespace GoLean.Reflect

structure MadeComplex where
  realWord : Option Nat
  imagWord : Option Nat
  target : Nat
  flags : Nat

/-- Go 1.27.0 reflect/value.go:3550–3560. An 8-byte destination
narrows each component independently. A 16-byte destination stores
both original words. The normalized permission is combined with the
indirect bit and the destination kind. -/
def makeComplex (readOnly : Bool) (real imag : BitVec 64) (size target : Nat) : MadeComplex :=
  let (r, i, kind) := if size = 8 then
    ((makeFloat false real 4 0).word, (makeFloat false imag 4 0).word, 15)
    else (some real.toNat, some imag.toNat, 16)
  let permission := if readOnly then 32 else 0
  ⟨r, i, target, permission ||| 128 ||| kind⟩

theorem makeComplex_wide (readOnly : Bool) (real imag : BitVec 64) (target : Nat) :
    makeComplex readOnly real imag 16 target =
      ⟨some real.toNat, some imag.toNat, target, if readOnly then 176 else 144⟩ := by
  cases readOnly <;> rfl

theorem makeComplex_narrow (readOnly : Bool) (real imag : BitVec 64) (target : Nat) :
    makeComplex readOnly real imag 8 target =
      ⟨(makeFloat false real 4 0).word, (makeFloat false imag 4 0).word,
        target, if readOnly then 175 else 143⟩ := by
  cases readOnly <;> rfl

theorem makeComplex_narrow_mixed (readOnly : Bool) (target : Nat) :
    makeComplex readOnly (BitVec.ofNat 64 0x3ff0000030000000)
      (BitVec.ofNat 64 0xfff8000000000001) 8 target =
      ⟨some 0x3f800002, none, target, if readOnly then 175 else 143⟩ ∧
    makeComplex readOnly (BitVec.ofNat 64 0x7ff0000000000001)
      (BitVec.ofNat 64 0xb690000000000000) 8 target =
      ⟨none, some 0x80000000, target, if readOnly then 175 else 143⟩ := by
  cases readOnly <;> exact ⟨rfl, rfl⟩

end GoLean.Reflect
