namespace GoLean.Debug.Dwarf

structure Common where
  size : BitVec 64
  name : List Nat

structure Basic where
  common : Common
  bitSize : BitVec 64
  bitOffset : BitVec 64
  dataBitOffset : BitVec 64

/-- Go 1.27.0 src/debug/dwarf/type.go:29. Return the original pointer, including nil. -/
def commonTypeCommon (ref : Option Nat) : Option Nat := ref

/-- Go 1.27.0 src/debug/dwarf/type.go:31. Read the stored byte size. -/
def commonTypeSize (value : Common) : BitVec 64 := value.size

/-- Go 1.27.0 src/debug/dwarf/type.go:46. Return the original pointer, including nil. -/
def basicTypeBasic (ref : Option Nat) : Option Nat := ref

/-- Go 1.27.0 src/debug/dwarf/type.go:48–53. Preserve a nonempty name
byte for byte and use a question mark for the empty name. -/
def basicTypeString (value : Basic) : List Nat :=
  if value.common.name.isEmpty then [63] else value.common.name

/-- Go 1.27.0 src/debug/dwarf/type.go:121–123. Prefix the element's
rendered name with the signed decimal array count inside brackets. -/
def arrayTypeString (count : BitVec 64) (element : List Nat) : List Nat :=
  (("[" ++ toString count.toInt ++ "]").toUTF8.data.toList.map UInt8.toNat) ++ element

/-- Go 1.27.0 src/debug/dwarf/type.go:125–130. An incomplete array has
size zero without observing the element size. Otherwise use int64 multiplication. -/
def arrayTypeSize (count : BitVec 64) (elementSize : Unit → BitVec 64) : BitVec 64 :=
  if count.toInt = -1 then 0 else count * elementSize ()

theorem commonTypeCommon_identity (ref : Option Nat) : commonTypeCommon ref = ref := rfl

theorem commonTypeSize_field (value : Common) : commonTypeSize value = value.size := rfl

theorem basicTypeBasic_identity (ref : Option Nat) : basicTypeBasic ref = ref := rfl

theorem basicTypeString_empty (value : Basic) (h : value.common.name = []) :
    basicTypeString value = [63] := by simp [basicTypeString, h]

theorem arrayTypeString_zero (element : List Nat) : arrayTypeString 0 element = [91, 48, 93] ++ element := rfl

theorem arrayTypeSize_incomplete (elementSize : Unit → BitVec 64) :
    arrayTypeSize (-1) elementSize = 0 := rfl

end GoLean.Debug.Dwarf
