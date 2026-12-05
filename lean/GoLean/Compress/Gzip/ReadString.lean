import GoLean.Hash.CRC32.Generic

namespace GoLean.Compress.Gzip

/-- Go 1.27.0 compress/gzip/gunzip.go:40–45. Error codes 1 and 2
stand for EOF and unexpected EOF. -/
def noEOF (error : Nat) : Nat := if error == 1 then 2 else error

structure StringResult where
  text : List Nat
  stored : List Nat
  consumed : Nat
  digest : UInt32
  error : Nat

private def crc (initial : UInt32) (bytes : List Nat) : UInt32 :=
  (GoLean.Hash.CRC32.simpleUpdate initial
    (some (GoLean.Hash.CRC32.simpleMakeTable 0xedb88320)) (bytes.map UInt8.ofNat)).getD initial

/-- Go 1.27.0 compress/gzip/gunzip.go:141–170. A scripted terminal
ReadByte result supplies zero and the error when input is exhausted. -/
def readString (initial : UInt32) (source : List Nat) (terminal : Nat) : StringResult :=
  let initialBytes := source.take 512
  match initialBytes.findIdx? (· == 0) with
  | some index =>
    let stored := initialBytes.take (index+1)
    ⟨stored.take index,stored,index+1,crc initial stored,0⟩
  | none =>
    if initialBytes.length == 512 then ⟨[],initialBytes,512,initial,3⟩
    else ⟨[],initialBytes ++ [0],initialBytes.length,initial,terminal⟩

theorem noEOF_eof : noEOF 1 = 2 := rfl
theorem noEOF_other (error : Nat) (other : error ≠ 1) : noEOF error = error := by
  simp [noEOF, other]

theorem readString_empty (initial : UInt32) (terminal : Nat) :
    readString initial [] terminal = ⟨[],[0],0,initial,terminal⟩ := rfl

end GoLean.Compress.Gzip
