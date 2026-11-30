namespace GoLean.Encoding.Json

structure StreamingEncoderReturn where
  bytesBufferPool : Bool
  outputCapacity : Option Nat
  scratchCapacity : Option Nat
  writerPresent : Bool

/-- Tracks pool selection and the retained slice headers after releasing the writer.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/pools.go#L101-L115 -/
def putStreamingEncoder (encoder : Option (Bool × Option Nat × Option Nat)) :
    Except Unit StreamingEncoderReturn :=
  match encoder with
  | none => .error ()
  | some (borrowed, output, scratch) =>
    let output := if borrowed then none else output.filter (· ≤ 65536)
    .ok ⟨borrowed, output, scratch.filter (· ≤ 65536), false⟩

theorem putStreamingEncoder_dropsBorrowed (output scratch : Option Nat) :
    putStreamingEncoder (some (true, output, scratch)) =
      .ok ⟨true, none, scratch.filter (· ≤ 65536), false⟩ := rfl

theorem putStreamingEncoder_retainsCutoff :
    putStreamingEncoder (some (false, some 65536, some 65536)) =
      .ok ⟨false, some 65536, some 65536, false⟩ := rfl

/-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/export.go#L70-L72 -/
def exportPutStreamingEncoder (encoder : Option (Bool × Option Nat × Option Nat)) :
    Except Unit StreamingEncoderReturn :=
  putStreamingEncoder encoder

theorem exportPutStreamingEncoder_forwards (encoder : Option (Bool × Option Nat × Option Nat)) :
    exportPutStreamingEncoder encoder = putStreamingEncoder encoder := rfl

end GoLean.Encoding.Json
