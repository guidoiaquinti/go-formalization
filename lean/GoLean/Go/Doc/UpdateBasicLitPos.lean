import Init.Data.BitVec.Lemmas

namespace GoLean.Go.Doc

structure BasicLitPosition (width : Nat) where
  valuePos : BitVec width
  valueEnd : BitVec width
  value : List UInt8
  kind : Nat

def basicLitEnd (lit : BasicLitPosition width) : BitVec width :=
  if lit.valueEnd = 0 then lit.valuePos + BitVec.ofNat width lit.value.length else lit.valueEnd

/-- Go 1.27.0, src/go/doc/example.go:729–735, with BasicLit.Pos and
    BasicLit.End from src/go/ast/ast.go:498,537–545. The position and
    displacement use native int width. Zero is token.NoPos. -/
def updateBasicLitPos (lit : Option (BasicLitPosition width)) (pos : BitVec width) :
    Option (BasicLitPosition width) :=
  lit.map fun lit =>
    let length := basicLitEnd lit - lit.valuePos
    {lit with valuePos := pos, valueEnd := if lit.valueEnd = 0 then 0 else pos + length}

theorem updateBasicLitPos_nil (pos : BitVec width) : updateBasicLitPos none pos = none := rfl

theorem updateBasicLitPos_implicit (lit : BasicLitPosition width) (pos : BitVec width)
    (implicitEnd : lit.valueEnd = 0) :
    updateBasicLitPos (some lit) pos = some {lit with valuePos := pos, valueEnd := 0} ∧
    basicLitEnd {lit with valuePos := pos, valueEnd := 0} =
      pos + BitVec.ofNat width lit.value.length := by
  simp [updateBasicLitPos, basicLitEnd, implicitEnd]

theorem updateBasicLitPos_explicit (lit : BasicLitPosition width) (pos : BitVec width)
    (explicitEnd : lit.valueEnd ≠ 0) :
    updateBasicLitPos (some lit) pos =
      some {lit with valuePos := pos, valueEnd := lit.valueEnd + (pos - lit.valuePos)} := by
  simp only [updateBasicLitPos, Option.map_some, basicLitEnd, ite_eq_right explicitEnd]
  rw [BitVec.sub_eq_add_neg, ← BitVec.add_assoc, BitVec.add_comm pos lit.valueEnd,
    BitVec.add_assoc, ← BitVec.sub_eq_add_neg]

theorem updateBasicLitPos_effectiveEnd (lit : BasicLitPosition width) (pos : BitVec width)
    (explicitEnd : lit.valueEnd ≠ 0) (updated : BasicLitPosition width)
    (moved : updateBasicLitPos (some lit) pos = some updated) :
    let displaced := lit.valueEnd + (pos - lit.valuePos)
    basicLitEnd updated = if displaced = 0 then pos + BitVec.ofNat width lit.value.length else displaced := by
  rw [updateBasicLitPos_explicit lit pos explicitEnd] at moved
  rw [← Option.some.inj moved]
  rfl

end GoLean.Go.Doc
