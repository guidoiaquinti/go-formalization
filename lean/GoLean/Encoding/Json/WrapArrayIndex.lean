import GoLean.Strconv.IntegerFormat

namespace GoLean.Encoding.Json

/-- An existing wrapper supplies its reversed suffix. The Boolean reports whether
that wrapper was retained.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/errors.go#L193-L201 -/
def wrapWithArrayIndex (suffix : Option (List Nat)) (index : Int) : Bool × List Nat :=
  let digits := (GoLean.Strconv.integerFormatUint (BitVec.ofInt 64 index) 10).getD []
  (suffix.isSome, suffix.getD [] ++ 47 :: digits)

theorem wrapWithArrayIndex_retainsWrapper (suffix : List Nat) (index : Int) :
    (wrapWithArrayIndex (some suffix) index).1 = true ∧
    (wrapWithArrayIndex (some suffix) index).2.take suffix.length = suffix := by
  simp [wrapWithArrayIndex]

theorem wrapWithArrayIndex_negativeOne :
    wrapWithArrayIndex none (-1) =
      (false, "/18446744073709551615".toUTF8.data.toList.map UInt8.toNat) := rfl

end GoLean.Encoding.Json
