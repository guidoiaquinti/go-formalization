namespace GoLean.Crypto.Md5

structure WriteBuffer where
  scratch : List (BitVec 8)
  buffered : Nat
  length : BitVec 64

structure DigestWriteResult where
  buffer : WriteBuffer
  compressed : List (BitVec 8)
  count : Nat

private def copyAt (scratch : List (BitVec 8)) (offset : Nat) (bytes : List (BitVec 8)) :=
  scratch.take offset ++ bytes ++ scratch.drop (offset + bytes.length)

/-- Go 1.27.0 crypto/md5/md5.go:126–166, with FIPS-only mode disabled.
The scratch array has 64 bytes and buffered is below 64. Compression is
observed as the ordered concatenation of the complete blocks dispatched. -/
def digestWrite (state : WriteBuffer) (input : List (BitVec 8)) : DigestWriteResult :=
  let filled := if state.buffered == 0 then [] else input.take (64 - state.buffered)
  let scratch := copyAt state.scratch state.buffered filled
  let filledLength := state.buffered + filled.length
  let flushed := filledLength == 64
  let pending := if flushed then 0 else filledLength
  let initialBlock := if flushed then scratch else []
  let remaining := input.drop filled.length
  let direct := remaining.length / 64 * 64
  let tail := remaining.drop direct
  let (scratch, buffered) := if tail.isEmpty then (scratch, pending)
    else (copyAt scratch 0 tail, tail.length)
  ⟨⟨scratch, buffered, state.length + BitVec.ofNat 64 input.length⟩,
    initialBlock ++ remaining.take direct, input.length⟩

theorem digestWrite_count (state : WriteBuffer) (input : List (BitVec 8)) :
    (digestWrite state input).count = input.length := rfl

theorem digestWrite_length (state : WriteBuffer) (input : List (BitVec 8)) :
    (digestWrite state input).buffer.length = state.length + BitVec.ofNat 64 input.length := rfl

end GoLean.Crypto.Md5
