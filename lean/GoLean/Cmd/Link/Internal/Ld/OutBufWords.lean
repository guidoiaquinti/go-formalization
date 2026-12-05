namespace GoLean.Cmd.Link.Internal.Ld.OutBufWords

structure Buffer where
  little : Bool
  offset : Int
  bytes : List Nat

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:89–93. Start with no
output storage and keep the selected architecture's byte order. -/
def newOutBuf (little : Bool) : Buffer := ⟨little, 0, []⟩

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:217–219. -/
def seekSet (out : Buffer) (position : Int) : Buffer := {out with offset := position}

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:221–223. -/
def offset (out : Buffer) : Int := out.offset

def write (out : Buffer) (data : List Nat) : Buffer :=
  let pos := out.offset.toNat
  let before := out.bytes.take pos ++ List.replicate (pos - out.bytes.length) 0
  ⟨out.little, out.offset+data.length, before ++ data ++ out.bytes.drop (pos+data.length)⟩

private def encode (width value : Nat) (little : Bool) : List Nat :=
  let bytes := (List.range width).map (fun i => (value / 256^i) % 256)
  if little then bytes else bytes.reverse

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:234–238. -/
def write8 (out : Buffer) (value : Nat) : Buffer := write out [value%256]

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:241–244. The error is nil. -/
def writeByte (out : Buffer) (value : Nat) : Buffer × Bool := (write8 out value, false)

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:246–249. -/
def write16 (out : Buffer) (value : Nat) : Buffer := write out (encode 2 value out.little)

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:251–254. -/
def write32 (out : Buffer) (value : Nat) : Buffer := write out (encode 4 value out.little)

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:256–259. -/
def write32b (out : Buffer) (value : Nat) : Buffer := write out (encode 4 value false)

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:261–264. -/
def write64 (out : Buffer) (value : Nat) : Buffer := write out (encode 8 value out.little)

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:266–269. -/
def write64b (out : Buffer) (value : Nat) : Buffer := write out (encode 8 value false)

theorem newOutBuf_empty (little : Bool) : (newOutBuf little).bytes = [] := rfl
theorem seekSet_position (out : Buffer) (position : Int) : (seekSet out position).offset = position := rfl
theorem offset_seekSet (out : Buffer) (position : Int) : offset (seekSet out position) = position := rfl
theorem write8_offset (out : Buffer) (value : Nat) : (write8 out value).offset = out.offset+1 := rfl
theorem writeByte_noError (out : Buffer) (value : Nat) : (writeByte out value).2 = false := rfl
theorem write16_offset (out : Buffer) (value : Nat) : (write16 out value).offset = out.offset+2 := by
  cases h : out.little <;> simp [write16, write, encode, h]
theorem write32_offset (out : Buffer) (value : Nat) : (write32 out value).offset = out.offset+4 := by
  cases h : out.little <;> simp [write32, write, encode, h]
theorem write32b_offset (out : Buffer) (value : Nat) : (write32b out value).offset = out.offset+4 := rfl
theorem write64_offset (out : Buffer) (value : Nat) : (write64 out value).offset = out.offset+8 := by
  cases h : out.little <;> simp [write64, write, encode, h]
theorem write64b_offset (out : Buffer) (value : Nat) : (write64b out value).offset = out.offset+8 := rfl

end GoLean.Cmd.Link.Internal.Ld.OutBufWords
