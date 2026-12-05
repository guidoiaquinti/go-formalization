import GoLean.Hash.Adler32.Update

namespace GoLean.Compress.Zlib

structure ReadFlow where
  digest : UInt32
  scratch : List Nat
  error : Nat

private def word (bytes : List Nat) : Nat :=
  bytes.foldl (fun value byte => 256*value+byte) 0

/-- Go 1.27.0 compress/zlib/reader.go:92–120. The inflater reply
includes decoded bytes and an error. Trailer input is read only after EOF. -/
def readerRead (state : ReadFlow) (inflater : Unit → List UInt8 × Nat)
    (trailer : Unit → List Nat × Nat) : ReadFlow × List UInt8 × Nat :=
  if state.error != 0 then (state,[],0)
  else
    let (bytes,error) := inflater ()
    let sum := GoLean.Hash.Adler32.updateWord state.digest bytes
    if error != 1 then (⟨sum,state.scratch,error⟩,bytes,0)
    else
      let (input,terminal) := trailer ()
      let consumed := min input.length 4
      let scratch := input.take 4 ++ state.scratch.drop consumed
      let error := if consumed < 4 then (if terminal == 1 then 2 else terminal)
        else if word scratch != sum.toNat then 3 else 1
      (⟨sum,scratch,error⟩,bytes,consumed)

/-- Go 1.27.0 compress/zlib/reader.go:125–131. The Boolean records
whether the inflater was closed. -/
def readerClose (state : ReadFlow) (backend : Unit → Nat) : ReadFlow × Bool :=
  if state.error != 0 && state.error != 1 then (state,false)
  else ({state with error := backend ()},true)

theorem readerRead_sticky (state : ReadFlow) (inflater : Unit → List UInt8 × Nat)
    (trailer : Unit → List Nat × Nat) (failed : state.error ≠ 0) :
    readerRead state inflater trailer = (state,[],0) := by
  simp [readerRead, failed]

theorem readerClose_sticky (state : ReadFlow) (backend : Unit → Nat)
    (failed : state.error ≠ 0) (notEOF : state.error ≠ 1) :
    readerClose state backend = (state,false) := by
  simp [readerClose, failed, notEOF]

end GoLean.Compress.Zlib
