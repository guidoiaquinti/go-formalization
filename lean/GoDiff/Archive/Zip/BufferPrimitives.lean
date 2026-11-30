import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.BufferPrimitives

open GoLean.Archive.Zip

private def bytesText (bytes : List BufferByte) : String :=
  String.intercalate "," (bytes.map (toString ∘ BitVec.toNat))

private def describe (b : Buffer) : String :=
  match b with
  | none => "nil"
  | some (storage, size) => s!"{size}:{storage.length}:{bytesText (storage.take size)}"

def main : IO Unit := runTuple fun row => do
  let tag :: present :: size :: n :: word :: tail := row |
    throw (IO.userError "expected operation, nonnil flag, length, sub count, word and backing bytes")
  let data := tail.map (BitVec.ofInt 8)
  let buffer := if present = 0 then none else some (data, size.toNat)
  let panicText := s!"panic|{describe buffer}|{bytesText data}"
  let renderRead : Option (Nat × Buffer) → String
    | none => panicText
    | some (value, rest) => s!"value:{value}|{describe rest}|{bytesText data}"
  let renderWrite : Option (Buffer × Buffer) → String
    | none => panicText
    | some (backing, rest) =>
      s!"write|{describe rest}|{bytesText ((backing.map Prod.fst).getD [])}"
  return match tag.toNat with
    | 0 => renderRead (readBufUint8 buffer)
    | 1 => renderRead (readBufUint16 buffer)
    | 2 => renderRead (readBufUint32 buffer)
    | 3 => renderRead (readBufUint64 buffer)
    | 4 => match readBufSub buffer n with
      | none => panicText
      | some (head, rest) => s!"sub:{describe head}|{describe rest}|{bytesText data}"
    | 5 => renderWrite (writeBufUint8 buffer (BitVec.ofInt 8 word))
    | 6 => renderWrite (writeBufUint16 buffer (BitVec.ofInt 16 word))
    | 7 => renderWrite (writeBufUint32 buffer (BitVec.ofInt 32 word))
    | _ => renderWrite (writeBufUint64 buffer (BitVec.ofInt 64 word))
