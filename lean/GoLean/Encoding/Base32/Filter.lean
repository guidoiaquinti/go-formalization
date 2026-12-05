import GoLean.Encoding.Base32.Decode

namespace GoLean.Encoding.Base32

/-- Go 1.27.0 encoding/base32/base32.go:295–297. -/
def corruptInputError (offset : BitVec 64) : String :=
  "illegal base32 data at input byte " ++ toString offset.toInt

structure ReaderReply where
  bytes : List Nat
  error : Nat

/-- Go 1.27.0 encoding/base32/base32.go:543–553. The source is read
before projection into the destination, also covering exact in-place use. -/
def stripNewlinesInto (destination source : List Nat) : List Nat × Nat :=
  let kept := stripNewlines source
  (kept ++ destination.drop kept.length, kept.length)

/-- Go 1.27.0 encoding/base32/base32.go:555–567. The script supplies
each underlying Read result and ends with an implicit EOF. -/
def newlineRead (destination : List Nat) : List ReaderReply → List Nat × Nat × Nat × Nat
  | [] => (destination, 0, 1, 0)
  | reply :: rest =>
    let written := reply.bytes ++ destination.drop reply.bytes.length
    if reply.bytes.isEmpty then (written, 0, reply.error, 1)
    else
      let (buffer,count) := stripNewlinesInto written reply.bytes
      if reply.error != 0 || count > 0 then (buffer, count, reply.error, 1)
      else
        let (buffer, count, error, calls) := newlineRead buffer rest
        (buffer, count, error, calls+1)

theorem stripNewlinesInto_empty (destination : List Nat) :
    stripNewlinesInto destination [] = (destination,0) := rfl

theorem newlineRead_emptyReply (destination : List Nat) (error : Nat) (rest : List ReaderReply) :
    newlineRead destination (⟨[],error⟩ :: rest) = (destination, 0, error, 1) := rfl

theorem newlineRead_finalError (destination : List Nat) (error : Nat) (rest : List ReaderReply)
    (failed : error ≠ 0) :
    newlineRead destination (⟨[13,10],error⟩ :: rest) =
      ([13,10] ++ destination.drop 2,0,error,1) := by
  simp [newlineRead, stripNewlinesInto, stripNewlines, failed]

theorem corruptInputError_negative :
    corruptInputError (BitVec.ofInt 64 (-1)) = "illegal base32 data at input byte -1" := rfl

end GoLean.Encoding.Base32
