import GoLean.Strconv.FloatFormat

namespace GoLean.Runtime.PrintFloat32

open GoLean.Strconv.FloatFormat (ftoa32)

/-- Normal emitted bytes of runtime.printfloat32. The binary32 carrier keeps
signed zeros, infinities and NaN payloads available to the formatter. -/
def printfloat32 (bits : BitVec 32) : List Nat :=
  ftoa32 [] bits 103 (-1)

theorem printfloat32_dispatch (bits : BitVec 32) :
    printfloat32 bits = ftoa32 [] bits 103 (-1) := rfl

theorem printfloat32_zero : printfloat32 0 = [48] := by decide
theorem printfloat32_negative_zero : printfloat32 0x80000000 = [45, 48] := by decide
theorem printfloat32_infinities :
    printfloat32 0x7f800000 = [43, 73, 110, 102] ∧
    printfloat32 0xff800000 = [45, 73, 110, 102] := by decide

theorem printfloat32_nan :
    printfloat32 0x7f800001 = [78, 97, 78] ∧
    printfloat32 0xffc00000 = [78, 97, 78] := by decide

set_option maxRecDepth 4096 in
theorem printfloat32_finite : printfloat32 0x3f800001 = [49, 46, 48, 48, 48, 48, 48, 48, 49] := by decide

end GoLean.Runtime.PrintFloat32
