import GoLean.Compiler.ObjectDataWrites
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.ObjectDataWrites

private def wire (r : DataSymbol × Nat) : String :=
  let (s,next) := r
  s!"{next}:{s.size}:{s.kind}:{String.intercalate "," (s.bytes.map toString)}"

def main : IO Unit := runTuple fun row => do
  let offset :: value :: generic :: ptr :: endian :: size :: kind :: raw := row |
    throw (IO.userError "expected ordinary symbol data")
  let s : DataSymbol := ⟨raw.map Int.toNat,size.toNat,kind.toNat⟩
  let off := offset.toNat
  let v := value.toNat
  let targetBig := endian != 0
  let align := fun width : Nat => off / width * width
  return String.intercalate "|" ([writeUint8 s off v,writeUint16 s (align 2) v targetBig,
    writeUint32 s (align 4) v targetBig,writeUintptr s (align ptr.toNat) v ptr.toNat targetBig,
    writeUintN s (align generic.toNat) v generic.toNat targetBig,writeBool s off (v % 2 != 0),
    writeUvarint s off v].map wire)
