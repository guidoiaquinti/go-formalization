import GoLean.Cmd.Link.Internal.Ld.OutBufWords

namespace GoLean.Cmd.Link.Internal.Ld.OutBufText

open OutBufWords (Buffer)

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:226–232. Copy bytes to
heap-backed storage and return the entire count with a nil error. -/
def write (out : Buffer) (bytes : List Nat) : Buffer × Nat :=
  (OutBufWords.write out bytes, bytes.length)

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:271–278. Copy the
whole string through its byte representation. -/
def writeString (out : Buffer) (bytes : List Nat) : Buffer :=
  OutBufWords.write out bytes

private def padding (pad : List Nat) (count : Nat) : List Nat :=
  (List.range count).map (fun i => pad[i % pad.length]!)

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:288–301. Truncate or
repeat padding; a negative count panics before writing. A nonempty
padding input is required when the requested length exceeds the string. -/
def writeStringPad (out : Buffer) (bytes : List Nat) (count : Int) (pad : List Nat) :
    Bool × Buffer :=
  if count < 0 then (true, out)
  else
    let fill := padding pad (count.toNat - bytes.length)
    (false, writeString out (bytes.take count.toNat ++ fill))

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:282–284. Use zero padding. -/
def writeStringN (out : Buffer) (bytes : List Nat) (count : Int) : Bool × Buffer :=
  writeStringPad out bytes count [0]

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:152–158. Return the
logical heap-backed data without moving the cursor. -/
def data (out : Buffer) : List Nat := out.bytes

theorem write_count (out : Buffer) (bytes : List Nat) : (write out bytes).2 = bytes.length := rfl
theorem writeString_offset (out : Buffer) (bytes : List Nat) :
    (writeString out bytes).offset = out.offset + bytes.length := rfl
theorem writeStringPad_negative (out : Buffer) (bytes pad : List Nat) (count : Int)
    (h : count < 0) : writeStringPad out bytes count pad = (true, out) := by
  simp [writeStringPad, h]
theorem writeStringN_negative (out : Buffer) (bytes : List Nat) (count : Int)
    (h : count < 0) : writeStringN out bytes count = (true, out) :=
  writeStringPad_negative _ _ _ _ h
theorem data_empty (little : Bool) : data (OutBufWords.newOutBuf little) = [] := rfl

end GoLean.Cmd.Link.Internal.Ld.OutBufText
