import GoLean.Strconv.FloatFormat

namespace GoLean.Runtime.PrintComplex128

open GoLean.Strconv.FloatFormat (appendComplex ftoa64)

/-- Normal emitted bytes of runtime.printcomplex128. Each component is
formatted in shortest general form at binary64 precision. -/
def printcomplex128 (re im : BitVec 64) : List Nat :=
  let real := ftoa64 [40] re 103 (-1)
  let imaginary := ftoa64 [] im 103 (-1)
  let sign := if imaginary.head?.any (fun b => b == 43 || b == 45) then [] else [43]
  real ++ sign ++ imaginary ++ [105, 41]

theorem printcomplex128_dispatch (re im : BitVec 64) :
    appendComplex [] re im 103 (-1) 128 = .ok (printcomplex128 re im) := rfl

theorem printcomplex128_signed (re im : BitVec 64)
    (sign : (ftoa64 [] im 103 (-1)).head? = some 43 ∨
      (ftoa64 [] im 103 (-1)).head? = some 45) :
    printcomplex128 re im = ftoa64 [40] re 103 (-1) ++ ftoa64 [] im 103 (-1) ++ [105, 41] := by
  rcases sign with sign | sign <;> simp [printcomplex128, sign]

theorem printcomplex128_unsigned (re im : BitVec 64)
    (noPlus : (ftoa64 [] im 103 (-1)).head? ≠ some 43)
    (noMinus : (ftoa64 [] im 103 (-1)).head? ≠ some 45) :
    printcomplex128 re im = ftoa64 [40] re 103 (-1) ++ [43] ++ ftoa64 [] im 103 (-1) ++ [105, 41] := by
  cases head : (ftoa64 [] im 103 (-1)).head? with
  | none => simp [printcomplex128, head]
  | some byte => simp_all [printcomplex128]

theorem printcomplex128_negative_zero :
    printcomplex128 0 0x8000000000000000 = [40, 48, 45, 48, 105, 41] := by decide

end GoLean.Runtime.PrintComplex128
