import GoLean.Strconv.FloatFormat

namespace GoLean.Runtime.PrintComplex64

open GoLean.Strconv.FloatFormat (ftoa32)

/-- Normal emitted bytes of runtime.printcomplex64. Each component is
formatted in shortest general form at binary32 precision. -/
def printcomplex64 (re im : BitVec 32) : List Nat :=
  let real := ftoa32 [40] re 103 (-1)
  let imaginary := ftoa32 [] im 103 (-1)
  let sign := if imaginary.head?.any (fun b => b == 43 || b == 45) then [] else [43]
  real ++ sign ++ imaginary ++ [105, 41]

theorem printcomplex64_signed (re im : BitVec 32)
    (sign : (ftoa32 [] im 103 (-1)).head? = some 43 ∨
      (ftoa32 [] im 103 (-1)).head? = some 45) :
    printcomplex64 re im = ftoa32 [40] re 103 (-1) ++ ftoa32 [] im 103 (-1) ++ [105, 41] := by
  rcases sign with sign | sign <;> simp [printcomplex64, sign]

theorem printcomplex64_unsigned (re im : BitVec 32)
    (noPlus : (ftoa32 [] im 103 (-1)).head? ≠ some 43)
    (noMinus : (ftoa32 [] im 103 (-1)).head? ≠ some 45) :
    printcomplex64 re im = ftoa32 [40] re 103 (-1) ++ [43] ++ ftoa32 [] im 103 (-1) ++ [105, 41] := by
  cases head : (ftoa32 [] im 103 (-1)).head? with
  | none => simp [printcomplex64, head]
  | some byte => simp_all [printcomplex64]

theorem printcomplex64_negative_zero :
    printcomplex64 0 0x80000000 = [40, 48, 45, 48, 105, 41] := by decide

set_option maxRecDepth 4096 in
theorem printcomplex64_finite :
    String.ofList ((printcomplex64 0x3f800001 0xbf800001).map Char.ofNat) =
      "(1.0000001-1.0000001i)" := by decide

end GoLean.Runtime.PrintComplex64
