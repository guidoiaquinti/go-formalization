namespace GoLean.Encoding.Base64

def corruptInputError (offset : BitVec 64) : String :=
  "illegal base64 data at input byte " ++ toString offset.toInt

structure ReaderReply where
  bytes : List Nat
  error : Nat

private def filtered (byte : Nat) : Bool := byte != 13 && byte != 10

/-- Go 1.27.0 encoding/base64/base64.go:621–639. The script supplies
each underlying Read result and ends with an implicit EOF. -/
def newlineRead (destination : List Nat) : List ReaderReply → List Nat × Nat × Nat × Nat
  | [] => (destination, 0, 1, 0)
  | reply :: rest =>
    let written := reply.bytes ++ destination.drop reply.bytes.length
    if reply.bytes.isEmpty then (written, 0, reply.error, 1)
    else
      let kept := reply.bytes.filter filtered
      if kept.isEmpty then
        let (buffer, count, error, calls) := newlineRead written rest
        (buffer, count, error, calls+1)
      else
        (kept ++ written.drop kept.length, kept.length, reply.error, 1)

theorem newlineRead_emptyReply (destination : List Nat) (error : Nat) (rest : List ReaderReply) :
    newlineRead destination (⟨[],error⟩ :: rest) = (destination, 0, error, 1) := rfl

theorem corruptInputError_negative :
    corruptInputError (BitVec.ofInt 64 (-1)) = "illegal base64 data at input byte -1" := rfl

end GoLean.Encoding.Base64
