import GoLean.Encoding.ASN1.BitString

namespace GoLean.Encoding.ASN1

private def copyPrefix (source dst : List Nat) : List Nat :=
  source ++ dst.drop source.length

/-- Go 1.27.0 marshal.go:33–39. -/
def byteEncoderLen (_b : Nat) : Nat := 1
def byteEncoderEncode (b : Nat) (dst : List Nat) : List Nat := copyPrefix [b] dst

/-- Go 1.27.0 marshal.go:43–51, with enough destination bytes. -/
def bytesEncoderLen (bytes : List Nat) : Nat := bytes.length
def bytesEncoderEncode (bytes dst : List Nat) : List Nat := copyPrefix bytes dst

/-- Go 1.27.0 marshal.go:55–63. String storage is represented by its bytes. -/
def stringEncoderLen (bytes : List Nat) : Nat := bytes.length
def stringEncoderEncode (bytes dst : List Nat) : List Nat := copyPrefix bytes dst

/-- Go 1.27.0 marshal.go:275–285, on well-formed content. -/
def bitStringEncoderLen (b : BitString) : Nat := b.bytes.length + 1
def bitStringEncoderEncode (b : BitString) (dst : List Nat) : List Nat :=
  copyPrefix ((8-b.length%8)%8 :: b.bytes) dst

theorem byteEncoderLen_one (b : Nat) : byteEncoderLen b = 1 := rfl
theorem byteEncoderEncode_write (b before : Nat) (tail : List Nat) :
    byteEncoderEncode b (before :: tail) = b :: tail := rfl
theorem bytesEncoderLen_empty : bytesEncoderLen [] = 0 := rfl
theorem bytesEncoderEncode_tail (bytes dst : List Nat) :
    (bytesEncoderEncode bytes dst).drop bytes.length = dst.drop bytes.length := by
  simp [bytesEncoderEncode, copyPrefix]
theorem stringEncoderLen_byteLength (bytes : List Nat) : stringEncoderLen bytes = bytes.length := rfl
theorem stringEncoderEncode_tail (bytes dst : List Nat) :
    (stringEncoderEncode bytes dst).drop bytes.length = dst.drop bytes.length := by
  simp [stringEncoderEncode, copyPrefix]
theorem bitStringEncoderLen_header (value : BitString) :
    bitStringEncoderLen value = value.bytes.length + 1 := rfl
theorem bitStringEncoderEncode_empty (head : Nat) (tail : List Nat) :
    bitStringEncoderEncode ⟨[],0⟩ (head :: tail) = 0 :: tail := rfl

end GoLean.Encoding.ASN1
