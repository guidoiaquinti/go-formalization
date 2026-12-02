import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

inductive ReadPanic where
  | callback (token : Nat)
  | bounds

abbrev ReadReply := Except ReadPanic (Int × Option Nat)

/-- Go 1.27.0 crypto/cipher/io.go:19–23. The backing list spans the
destination capacity. Reader and stream replies carry their mutations even
when they panic. The last component records whether the stream ran. -/
def streamReaderRead (reader : ReadReply × List (BitVec 8))
    (stream : List (BitVec 8) → Except ReadPanic Unit × List (BitVec 8)) :
    ReadReply × List (BitVec 8) × Bool :=
  let (reply, backing) := reader
  match reply with
  | .error panicValue => (.error panicValue, backing, false)
  | .ok (count, _) =>
    if count < 0 ∨ (backing.length : Int) < count then
      (.error .bounds, backing, false)
    else
      let (status, changed) := stream (backing.take count.toNat)
      let finalReply := match status with
        | .ok _ => reply
        | .error panicValue => .error panicValue
      (finalReply, changed ++ backing.drop count.toNat, true)

theorem streamReaderRead_readerPanic (backing : List (BitVec 8)) (token : Nat)
    (stream : List (BitVec 8) → Except ReadPanic Unit × List (BitVec 8)) :
    streamReaderRead (.error (.callback token), backing) stream =
      (.error (.callback token), backing, false) := rfl

theorem streamReaderRead_fullResult (backing : List (BitVec 8)) (err : Option Nat)
    (transform : List (BitVec 8) → List (BitVec 8)) :
    streamReaderRead (.ok (backing.length, err), backing)
      (fun input => (.ok (), transform input)) =
      (.ok (backing.length, err), transform backing, true) := by
  simp [streamReaderRead]

end GoLean.Crypto.Cipher
