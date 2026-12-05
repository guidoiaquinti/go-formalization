import GoLean.Runtime.PrintBool
import GoLean.Runtime.PrintComplex64
import GoLean.Runtime.PrintComplex128
import GoLean.Runtime.PrintFloat32
import GoLean.Runtime.PrintFloat64
import GoLean.Runtime.PrintIndented
import GoLean.Runtime.PrintInt
import GoLean.Runtime.PrintUint

namespace GoLean.Runtime.PrintAnyCustomType

inductive Scalar where
  | text (value : List (BitVec 8))
  | boolean (value : Bool)
  | signed (value : Int)
  | unsigned (value : Nat)
  | uintptr (value : Nat)
  | float32 (bits : BitVec 32)
  | float64 (bits : BitVec 64)
  | complex64 (re im : BitVec 32)
  | complex128 (re im : BitVec 64)

private def ascii (value : String) : List Nat := value.toList.map Char.toNat

private def wrap (value : List Nat) : List Nat := 40 :: (value ++ [41])

/-- Diagnostic output for a genuine named scalar in an interface.
The name is supplied as its runtime UTF-8 bytes. -/
def printanycustomtype (name : List Nat) (value : Scalar) : List Nat :=
  name ++ match value with
    | .text raw => wrap (34 :: ((PrintIndented.printindented raw).map BitVec.toNat ++ [34]))
    | .boolean b => wrap (ascii (PrintBool.printbool b))
    | .signed z => wrap (ascii (PrintInt.printint z))
    | .unsigned n => wrap (ascii (PrintUint.printuint n))
    | .uintptr n => wrap (ascii (PrintUint.printuint n))
    | .float32 bits => wrap (PrintFloat32.printfloat32 bits)
    | .float64 bits => wrap (PrintFloat64.printfloat64 bits)
    | .complex64 re im => PrintComplex64.printcomplex64 re im
    | .complex128 re im => PrintComplex128.printcomplex128 re im

theorem printanycustomtype_text (name : List Nat) (raw : List (BitVec 8)) :
    printanycustomtype name (.text raw) =
      name ++ [40, 34] ++ (PrintIndented.printindented raw).map BitVec.toNat ++ [34, 41] := by
  simp [printanycustomtype, wrap, List.append_assoc]

theorem printanycustomtype_boolean (name : List Nat) (b : Bool) :
    printanycustomtype name (.boolean b) =
      name ++ [40] ++ (PrintBool.printbool b).toList.map Char.toNat ++ [41] := by
  simp [printanycustomtype, wrap, ascii, List.append_assoc]

theorem printanycustomtype_signed (name : List Nat) (z : Int) :
    printanycustomtype name (.signed z) =
      name ++ [40] ++ (PrintInt.printint z).toList.map Char.toNat ++ [41] := by
  simp [printanycustomtype, wrap, ascii, List.append_assoc]

theorem printanycustomtype_unsigned (name : List Nat) (n : Nat) :
    printanycustomtype name (.unsigned n) =
      name ++ [40] ++ (PrintUint.printuint n).toList.map Char.toNat ++ [41] := by
  simp [printanycustomtype, wrap, ascii, List.append_assoc]

theorem printanycustomtype_uintptr (name : List Nat) (n : Nat) :
    printanycustomtype name (.uintptr n) =
      name ++ [40] ++ (PrintUint.printuint n).toList.map Char.toNat ++ [41] := by
  simp [printanycustomtype, wrap, ascii, List.append_assoc]

theorem printanycustomtype_float32 (name : List Nat) (bits : BitVec 32) :
    printanycustomtype name (.float32 bits) =
      name ++ [40] ++ PrintFloat32.printfloat32 bits ++ [41] := by
  simp [printanycustomtype, wrap, List.append_assoc]

theorem printanycustomtype_float64 (name : List Nat) (bits : BitVec 64) :
    printanycustomtype name (.float64 bits) =
      name ++ [40] ++ PrintFloat64.printfloat64 bits ++ [41] := by
  simp [printanycustomtype, wrap, List.append_assoc]

theorem printanycustomtype_complex64 (name : List Nat) (re im : BitVec 32) :
    printanycustomtype name (.complex64 re im) = name ++ PrintComplex64.printcomplex64 re im := rfl

theorem printanycustomtype_complex128 (name : List Nat) (re im : BitVec 64) :
    printanycustomtype name (.complex128 re im) = name ++ PrintComplex128.printcomplex128 re im := rfl

end GoLean.Runtime.PrintAnyCustomType
