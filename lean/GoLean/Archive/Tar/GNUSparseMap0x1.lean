import GoLean.Archive.Tar.SparseMetadata
import GoLean.Strconv.ParseIntegers

namespace GoLean.Archive.Tar

def sparseMapDecimal (width : Nat) (text : String) : Option Int :=
  if text.isEmpty then none
  else
    let bytes := text.toUTF8.data.toList.map UInt8.toNat
    let (value, status) := GoLean.Strconv.ParseIntegers.parseInt width bytes 10 (Int.ofNat width)
    if status == .ok then some value else none

def sparseMapEntries : List String → Nat → Except String (List SparseEntry)
  | [], _ => .ok []
  | offset :: length :: rest, count => do
    let some off := sparseMapDecimal 64 offset | throw "header"
    let some len := sparseMapDecimal 64 length | throw "header"
    if count ≥ 1048576 then throw "too long"
    return ⟨off, len⟩ :: (← sparseMapEntries rest (count + 1))
  | _, _ => .error "header"

/-- Go 1.27.0, src/archive/tar/reader.go:607–641.
Go first bounds the native count and then validates the exact token count. -/
def readGNUSparseMap0x1 (width : Nat) (count map : String) : Except String (List SparseEntry) := do
  let some count := sparseMapDecimal width count | throw "header"
  if count < 0 || (BitVec.ofInt width (2 * count)).toInt < count then throw "header"
  let tokens := if map.isEmpty then [] else map.splitOn ","
  if Int.ofNat tokens.length != 2 * count then throw "header"
  sparseMapEntries tokens 0

theorem readGNUSparseMap0x1_missingCount (width : Nat) (map : String) :
    readGNUSparseMap0x1 width "" map = .error "header" := by
  simp [readGNUSparseMap0x1, sparseMapDecimal] <;> rfl

end GoLean.Archive.Tar
