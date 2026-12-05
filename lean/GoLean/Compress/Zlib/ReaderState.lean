import GoLean.Hash.Adler32.Update

namespace GoLean.Compress.Zlib

structure ReaderState where
  scratch : List Nat
  consumed : Nat
  error : Nat
  inflater : Bool
  digest : Bool

private def copyScratch (scratch input : List Nat) (count : Nat) : List Nat :=
  let bytes := input.take count
  bytes ++ scratch.drop bytes.length

private def readWord (bytes : List Nat) : Nat :=
  bytes.foldl (fun value byte => 256*value + byte) 0

/-- Go 1.27.0 compress/zlib/reader.go:133–176. The source supplies a
finite header prefix with EOF or a scripted terminal error. Inflate
initialization is projected as presence. -/
def readerReset (prior : Bool) (source : List Nat) (dict : List UInt8)
    (terminal : Nat) : ReaderState :=
  let scratch := copyScratch [0,0,0,0] source 2
  if source.length < 2 then ⟨scratch,source.length,terminal,prior,false⟩
  else
    let first := scratch.head!
    let header := readWord (scratch.take 2)
    if first % 16 != 8 || first / 16 > 7 || header % 31 != 0 then ⟨scratch,2,2,prior,false⟩
    else if (scratch[1]! / 32) % 2 == 0 then ⟨scratch,2,0,true,true⟩
    else
      let tail := source.drop 2
      let scratch := copyScratch scratch tail 4
      if tail.length < 4 then ⟨scratch,source.length,terminal,prior,false⟩
      else if readWord scratch != (GoLean.Hash.Adler32.checksum dict).toNat then
        ⟨scratch,6,3,prior,false⟩
      else ⟨scratch,6,0,true,true⟩

def newReaderDict (source : List Nat) (dict : List UInt8) (terminal : Nat) :
    Except Nat ReaderState :=
  let state := readerReset false source dict terminal
  if state.error == 0 then .ok state else .error state.error

def newReader (source : List Nat) (terminal : Nat) : Except Nat ReaderState :=
  newReaderDict source [] terminal

theorem readerReset_empty (prior : Bool) (dict : List UInt8) (terminal : Nat) :
    readerReset prior [] dict terminal = ⟨[0,0,0,0],0,terminal,prior,false⟩ := rfl

theorem newReaderDict_short (byte terminal : Nat) (dict : List UInt8) (failed : terminal ≠ 0) :
    newReaderDict [byte] dict terminal = .error terminal := by
  simp [newReaderDict, readerReset, failed]

theorem newReader_empty (terminal : Nat) (failed : terminal ≠ 0) :
    newReader [] terminal = .error terminal := by
  simp [newReader, newReaderDict, readerReset, failed]

end GoLean.Compress.Zlib
