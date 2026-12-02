import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

inductive WriteError where
  | shortWrite
  | underlying (token : Nat)

abbrev WriteReply := Except Nat (Int × Option WriteError)

/-- Go 1.27.0 crypto/cipher/io.go:36–44. The stream receives a zeroed
destination. The optional trace records the bytes passed to the writer.
The Except error denotes a propagated panic payload. -/
def streamWriterWrite (source : List (BitVec 8))
    (stream : List (BitVec 8) → List (BitVec 8) → Except Nat (List (BitVec 8)))
    (writer : List (BitVec 8) → WriteReply) : WriteReply × Option (List (BitVec 8)) :=
  match stream (List.replicate source.length 0) source with
  | .error panicValue => (.error panicValue, none)
  | .ok output =>
    let reply := (writer output).map fun (count, err) =>
      (count, if count ≠ (source.length : Int) && err.isNone then some .shortWrite else err)
    (reply, some output)

theorem streamWriterWrite_short (source output : List (BitVec 8)) (count : Int)
    (short : count ≠ (source.length : Int)) :
    streamWriterWrite source (fun _ _ => .ok output) (fun _ => .ok (count, none)) =
      (.ok (count, some .shortWrite), some output) := by
  simp [streamWriterWrite, Except.map, short]

theorem streamWriterWrite_streamPanic (source : List (BitVec 8)) (token : Nat)
    (writer : List (BitVec 8) → WriteReply) :
    streamWriterWrite source (fun _ _ => .error token) writer = (.error token, none) := rfl

end GoLean.Crypto.Cipher
