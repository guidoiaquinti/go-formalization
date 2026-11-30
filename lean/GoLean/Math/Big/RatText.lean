import GoLean.Math.Big.RatConstruct

namespace GoLean.Math.Big

structure RatComponent where
  value : Int
  shared : Bool

def ratNum (r : RatValue) : RatComponent := ⟨r.numerator, true⟩

def ratDenom (r : RatValue) : RatComponent :=
  if r.denominator == 0 then ⟨1, false⟩ else ⟨r.denominator, true⟩

private def fractionText (r : RatValue) : String :=
  s!"{r.numerator}/{(ratDenom r).value}"

private def textBytes (s : String) : List UInt8 := s.toUTF8.data.toList

structure RatTextAppend where
  output : List UInt8
  original : List UInt8
  reused : Bool

private def appendStage (s : RatTextAppend) (bytes : List UInt8) : RatTextAppend :=
  let out := s.output ++ bytes
  if s.reused && out.length ≤ s.original.length then
    ⟨out, out ++ s.original.drop out.length, true⟩
  else ⟨out, s.original, false⟩

private def beginAppend (backing : List UInt8) (length : Nat) : RatTextAppend :=
  ⟨backing.take length, backing, true⟩

def ratMarshal (r : RatValue) (backing : List UInt8) (length : Nat) : RatTextAppend :=
  let s := appendStage (beginAppend backing length) (textBytes (toString r.numerator))
  let s := appendStage s [47]
  appendStage s (textBytes (toString (ratDenom r).value))

def ratString (r : RatValue) : String := fractionText r

def ratRatString (r : RatValue) : String :=
  if ratIsInt r then toString r.numerator else ratString r

def ratAppendText (r : RatValue) (backing : List UInt8) (length : Nat) : RatTextAppend :=
  if ratIsInt r then appendStage (beginAppend backing length) (textBytes (toString r.numerator))
  else ratMarshal r backing length

def ratMarshalText (r : RatValue) : List UInt8 := (ratAppendText r [] 0).output

/-- Divide the absolute numerator at the requested decimal scale and use the
    unsigned remainder to round exact halves up before restoring the sign. -/
def ratFloatString (r : RatValue) (precision : Int) : String :=
  let d := (ratDenom r).value.toNat
  let p := 10 ^ precision.toNat
  let scaled := r.numerator.natAbs * p
  let rounded := scaled / d + if 2 * (scaled % d) ≥ d then 1 else 0
  let sign := if r.numerator < 0 then "-" else ""
  let whole := toString (rounded / p)
  if precision ≤ 0 then sign ++ whole else
    let suffix := toString (rounded % p)
    sign ++ whole ++ "." ++ String.ofList (List.replicate (precision.toNat - suffix.length) '0') ++ suffix

private def factors (prime : Nat) : Nat → Nat → Nat × Nat
  | 0, n => (0, n)
  | fuel + 1, n =>
    if n % prime != 0 then (0, n)
    else let (count, rest) := factors prime fuel (n / prime); (count + 1, rest)

def ratFloatPrec (r : RatValue) : Nat × Bool :=
  let d := (ratDenom r).value.toNat
  let (two, rest) := factors 2 (d.log2+1) d
  let (five, final) := factors 5 (rest.log2+1) rest
  (max two five, final == 1)

theorem ratNum_zero : (ratNum ⟨0, 0⟩).value = 0 ∧ (ratNum ⟨0, 0⟩).shared = true := ⟨rfl, rfl⟩
theorem ratDenom_zero : (ratDenom ⟨0, 0⟩).value = 1 ∧ (ratDenom ⟨0, 0⟩).shared = false := ⟨rfl, rfl⟩
theorem ratMarshal_zero : (ratMarshal ⟨0, 0⟩ [] 0).output = [48, 47, 49] := rfl
theorem ratMarshal_partialGrowth :
    (ratMarshal ⟨3, 17⟩ [33, 99, 99] 1).original = [33, 51, 47] ∧
    (ratMarshal ⟨3, 17⟩ [33, 99, 99] 1).reused = false := ⟨rfl, rfl⟩

theorem ratString_zero : ratString ⟨0, 0⟩ = "0/1" := rfl
theorem ratRatString_zero : ratRatString ⟨0, 0⟩ = "0" := rfl
theorem ratAppendText_integer : (ratAppendText ⟨7, 1⟩ [33, 99] 1).original = [33, 55] := rfl
theorem ratMarshalText_integer : ratMarshalText ⟨-7, 1⟩ = [45, 55] := rfl
theorem ratFloatString_half : ratFloatString ⟨-1, 8⟩ 2 = "-0.13" := by decide
theorem ratFloatPrec_repeating : ratFloatPrec ⟨1, 6⟩ = (1, false) := rfl

end GoLean.Math.Big
