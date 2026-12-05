import GoLean.Bufio.WriterStream

namespace GoLean.Internal.Coverage.EncodeCounter

open GoLean.Bufio

def writeBytes (writer : SmallWriter) (input : List Nat) : SmallWriter × Nat :=
  if input.isEmpty then (writer, 0)
  else
    let (written, next) := writerWrite writer input
    (next, if next.error != 0 then next.error else if written != input.length then 2 else 0)

theorem writeBytes_empty (writer : SmallWriter) : writeBytes writer [] = (writer, 0) := rfl

theorem writeBytes_sticky (writer : SmallWriter) (input : List Nat)
    (nonempty : input ≠ []) (sticky : writer.error ≠ 0) :
    writeBytes writer input = (writer, writer.error) := by
  cases input with
  | nil => contradiction
  | cons first rest => simp [writeBytes, writerWrite_sticky _ _ sticky, sticky]

end GoLean.Internal.Coverage.EncodeCounter
