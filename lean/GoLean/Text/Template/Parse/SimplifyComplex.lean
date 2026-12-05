import GoLean.Text.Template.Parse.NumberCopy
import Init.Data.SInt.Float

namespace GoLean.Text.Template.Parse

private def ieeeFloat (bits : BitVec 64) : Float := Float.ofBits (UInt64.ofNat bits.toNat)

/-- The host's conversion results are projected explicitly. Go permits
    architecture-specific results when a float is outside an integer type's
    range. Rounding back to float64 and equality are modeled here. -/
structure ComplexIntegerCasts where
  signed : Int64
  unsigned : UInt64

/-- Go 1.27.0, src/text/template/parse/node.go:721–734. Real and
    imaginary bits are preserved; a nil receiver panics. -/
def numberNodeSimplifyComplex (node : Option NumberNodeFields) (casts : ComplexIntegerCasts) :
    Option NumberNodeFields :=
  node.map fun old =>
    if ieeeFloat old.complexImagBits == 0 then
      let real := ieeeFloat old.complexRealBits
      let isInt := casts.signed.toFloat == real
      let isUint := casts.unsigned.toFloat == real
      { old with
        isFloat := true
        floatBits := old.complexRealBits
        isInt := isInt
        isUint := isUint
        int64 := if isInt then casts.signed.toInt else old.int64
        uint64 := if isUint then BitVec.ofNat 64 casts.unsigned.toNat else old.uint64 }
    else { old with isFloat := false }

theorem numberNodeSimplifyComplex_nil (casts : ComplexIntegerCasts) :
    numberNodeSimplifyComplex none casts = none := rfl

theorem numberNodeSimplifyComplex_nonzero (node : NumberNodeFields) (casts : ComplexIntegerCasts)
    (nonzero : (ieeeFloat node.complexImagBits == 0) = false) :
    numberNodeSimplifyComplex (some node) casts = some {node with isFloat := false} := by
  simp [numberNodeSimplifyComplex, nonzero]

/-- Independently of each other, the signed and unsigned slots change
    exactly when their respective round trips compare equal. -/
theorem numberNodeSimplifyComplex_real (node : NumberNodeFields) (casts : ComplexIntegerCasts)
    (zero : (ieeeFloat node.complexImagBits == 0) = true) :
    numberNodeSimplifyComplex (some node) casts =
      some ⟨node.nodeType, node.pos, node.tree,
        casts.signed.toFloat == ieeeFloat node.complexRealBits,
        casts.unsigned.toFloat == ieeeFloat node.complexRealBits,
        true, node.isComplex,
        if casts.signed.toFloat == ieeeFloat node.complexRealBits then casts.signed.toInt else node.int64,
        if casts.unsigned.toFloat == ieeeFloat node.complexRealBits then
          BitVec.ofNat 64 casts.unsigned.toNat else node.uint64,
        node.complexRealBits, node.complexRealBits, node.complexImagBits, node.text, node.identity⟩ := by
  simp [numberNodeSimplifyComplex, zero]

end GoLean.Text.Template.Parse
