import GoLean.Encoding.Binary.EndianRead

namespace GoLean.Internal.Coverage.DecodeMeta

structure FileHeader where
  entries : Nat
  mode : Nat
  granularity : Nat
  hash : List Nat

def numPackages (header : FileHeader) : Nat := header.entries
def counterMode (header : FileHeader) : Nat := header.mode
def counterGranularity (header : FileHeader) : Nat := header.granularity
def fileHash (header : FileHeader) : List Nat := header.hash

/-- A single buffered read supplies bytes or a source error. -/
def rdUint64 (read : Except Nat (List (BitVec 8))) : Except Nat Nat :=
  match read with
  | .error e => .error e
  | .ok bytes =>
    if bytes.length = 8 then
      (GoLean.Encoding.Binary.littleUint64 bytes).elim (.error 3) Except.ok
    else .error 3

theorem numPackages_field (header : FileHeader) : numPackages header = header.entries := rfl
theorem counterMode_field (header : FileHeader) : counterMode header = header.mode := rfl
theorem counterGranularity_field (header : FileHeader) :
    counterGranularity header = header.granularity := rfl
theorem fileHash_field (header : FileHeader) : fileHash header = header.hash := rfl
theorem rdUint64_error (e : Nat) : rdUint64 (.error e) = .error e := rfl

end GoLean.Internal.Coverage.DecodeMeta
