import GoLean.Internal.Trace.Raw.ReaderReadArgs
import GoLean.Internal.Trace.Raw.ReaderReadData

namespace GoLean.Internal.Trace.Raw

open GoLean.Encoding.Binary (ReaderError)

structure BinaryEventSpec where
  fixedArgs : Nat
  stack : Bool
  hasData : Bool

structure BinaryEvent where
  version : UInt32
  kind : BitVec 8
  args : List (BitVec 64)
  data : List (BitVec 8)

inductive BinaryEventError where
  | stream (cause : ReaderError)
  | invalidType (kind : BitVec 8)

private def readFrames (onEnd : ReaderError) :
    Nat → List (BitVec 8) → Except ReaderError (List (BitVec 64)) × List (BitVec 8)
  | 0, bytes => (.ok [], bytes)
  | n + 1, bytes =>
    match readerReadArgs onEnd 4 bytes with
    | (.error err, rest) => (.error err, rest)
    | (.ok frame, rest) =>
      let (tail, final) := readFrames onEnd n rest
      (tail.map (frame ++ ·), final)

/-- Go 1.27.0, src/internal/trace/raw/reader.go:41–82.
The supplied lookup represents nonzero event types within the version's spec table. -/
def readerReadEvent (width : Nat) (onEnd : ReaderError) (version : UInt32)
    (lookup : BitVec 8 → Option BinaryEventSpec) (bytes : List (BitVec 8)) :
    Except BinaryEventError BinaryEvent × List (BitVec 8) :=
  match bytes with
  | [] => (.error (.stream onEnd), [])
  | kind :: tail =>
    match if kind == 0 then none else lookup kind with
    | none => (.error (.invalidType kind), tail)
    | some spec =>
      match readerReadArgs onEnd spec.fixedArgs tail with
      | (.error err, rest) => (.error (.stream err), rest)
      | (.ok fixed, rest) =>
        let count := (BitVec.ofNat width (fixed[1]?.getD 0).toNat).toInt.toNat
        let (frames, rest) := if spec.stack then readFrames onEnd count rest else (.ok [], rest)
        match frames with
        | .error err => (.error (.stream err), rest)
        | .ok frames =>
          let (payload, rest) := if spec.hasData then readerReadData width onEnd rest else (.ok [], rest)
          match payload with
          | .error err => (.error (.stream err), rest)
          | .ok payload => (.ok ⟨version, kind, fixed ++ frames, payload⟩, rest)

theorem readerReadEvent_empty (width : Nat) (onEnd : ReaderError) (version : UInt32)
    (lookup : BitVec 8 → Option BinaryEventSpec) :
    readerReadEvent width onEnd version lookup [] = (.error (.stream onEnd), []) := rfl

theorem readerReadEvent_reservedType (width : Nat) (onEnd : ReaderError) (version : UInt32)
    (lookup : BitVec 8 → Option BinaryEventSpec) (rest : List (BitVec 8)) :
    readerReadEvent width onEnd version lookup (0 :: rest) = (.error (.invalidType 0), rest) := rfl

end GoLean.Internal.Trace.Raw
