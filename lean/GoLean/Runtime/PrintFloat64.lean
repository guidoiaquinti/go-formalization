import GoLean.Strconv.FloatFormat

namespace GoLean.Runtime.PrintFloat64

open GoLean.Strconv.FloatFormat (appendFloat ftoa64)

/-- Normal emitted bytes of runtime.printfloat64. The binary64 carrier keeps
signed zeros, infinities and NaN payloads available to the formatter. -/
def printfloat64 (bits : BitVec 64) : List Nat :=
  ftoa64 [] bits 103 (-1)

theorem printfloat64_dispatch (bits : BitVec 64) :
    appendFloat [] bits 103 (-1) 64 = .ok (printfloat64 bits) := rfl

theorem printfloat64_zero : printfloat64 0 = [48] := by decide
theorem printfloat64_negative_zero : printfloat64 0x8000000000000000 = [45, 48] := by decide
theorem printfloat64_infinities :
    printfloat64 0x7ff0000000000000 = [43, 73, 110, 102] ∧
    printfloat64 0xfff0000000000000 = [45, 73, 110, 102] := by decide

theorem printfloat64_nan :
    printfloat64 0x7ff0000000000001 = [78, 97, 78] ∧
    printfloat64 0xfff8000000000000 = [78, 97, 78] := by decide

end GoLean.Runtime.PrintFloat64
