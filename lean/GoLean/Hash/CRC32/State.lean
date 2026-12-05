namespace GoLean.Hash.CRC32

/-- A raw CRC word and abstract table identity. An absent state represents a nil pointer. -/
structure Digest where
  word : UInt32
  table : Bool

def size (_ : Option Digest) : Nat := 4

def blockSize (_ : Option Digest) : Nat := 1

/-- Go 1.27.0, src/hash/crc32/crc32.go:164. -/
def reset : Option Digest → Option Digest :=
  Option.map fun d => { d with word := 0 }

def sum32 : Option Digest → Option UInt32 :=
  Option.map Digest.word

private def wordBytes (word : UInt32) : List UInt8 :=
  [(word >>> 24).toUInt8, (word >>> 16).toUInt8, (word >>> 8).toUInt8, word.toUInt8]

structure SumResult where
  returned : Option (List UInt8)
  backing : List UInt8
  reuse : Bool

/-- Go 1.27.0, src/hash/crc32/crc32.go:232. The CRC word is read before
appending. The model observes the live prefix and the old backing array. -/
def sum : Option Digest → Nat → List UInt8 → SumResult
  | none, _, backing => ⟨none, backing, false⟩
  | some d, length, backing =>
    let appended := backing.take length ++ wordBytes d.word
    let reuse := length + 4 ≤ backing.length
    ⟨some appended, if reuse then appended ++ backing.drop (length + 4) else backing, reuse⟩

theorem size_fixed (d : Option Digest) : size d = 4 := rfl
theorem blockSize_fixed (d : Option Digest) : blockSize d = 1 := rfl

theorem reset_clearsWord (d : Digest) : reset (some d) = some ⟨0, d.table⟩ := rfl
theorem reset_nil : reset none = none := rfl

theorem sum32_rawWord (d : Digest) : sum32 (some d) = some d.word := rfl
theorem sum32_nil : sum32 none = none := rfl

theorem sum_nil (n : Nat) (backing : List UInt8) :
    (sum none n backing).returned = none ∧ (sum none n backing).backing = backing :=
  ⟨rfl, rfl⟩

theorem sum_bigEndian (table : Bool) (n : Nat) (backing : List UInt8) :
    (sum (some ⟨0x80ff001a, table⟩) n backing).returned =
      some (backing.take n ++ [128, 255, 0, 26]) := by
  have bytes : wordBytes 0x80ff001a = [128, 255, 0, 26] := by decide
  simp [sum, bytes]

theorem sum_exactFit (d : Digest) (n : Nat) (backing : List UInt8)
    (room : backing.length = n + 4) : (sum (some d) n backing).reuse = true := by
  simp [sum, room]

end GoLean.Hash.CRC32
