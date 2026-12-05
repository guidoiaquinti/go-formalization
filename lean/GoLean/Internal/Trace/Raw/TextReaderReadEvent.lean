import GoLean.Internal.Trace.Raw.NextLine
import GoLean.Internal.Trace.Raw.ReadArgs
import GoLean.Internal.Trace.Raw.ReadData

namespace GoLean.Internal.Trace.Raw

structure TextEventSpec where
  kind : Nat
  args : List (List Nat)
  stack : Bool
  hasData : Bool

structure TextEvent where
  version : UInt32
  kind : Nat
  args : List Nat
  data : Option (List Nat)

private def frameFields : List (List Nat) :=
  [[112, 99], [102, 117, 110, 99], [102, 105, 108, 101], [108, 105, 110, 101]]

private def readTextFrames (failed : Bool) :
    Nat → List (List Nat) → Except Nat (List Nat) × List (List Nat)
  | 0, lines => (.ok [], lines)
  | n + 1, lines =>
    match nextLine failed lines with
    | (.eof, tail) => (.error 5, tail)
    | (.scannerError, tail) => (.error 2, tail)
    | (.line line, tail) =>
      match readArgs line frameFields with
      | .error _ => (.error 6, tail)
      | .ok frame =>
        let (rest, final) := readTextFrames failed n tail
        (rest.map (frame ++ ·), final)

private def readTextPayload (failed : Bool) (lines : List (List Nat)) :
    Except Nat (Option (List Nat)) × List (List Nat) :=
  match nextLine failed lines with
  | (.eof, tail) => (.error 7, tail)
  | (.scannerError, tail) => (.error 2, tail)
  | (.line line, tail) =>
    match readData line with
    | .error _ => (.error 8, tail)
    | .ok payload => (.ok (some payload), tail)

/-- Go 1.27.0, src/internal/trace/raw/textreader.go:68–120.
The lookup resolves an event name using the reader's initialized metadata. -/
def textReaderReadEvent (width : Nat) (failed : Bool) (version : UInt32)
    (lookup : List Nat → Option TextEventSpec) (lines : List (List Nat)) :
    Except Nat TextEvent × List (List Nat) :=
  match nextLine failed lines with
  | (.eof, tail) => (.error 1, tail)
  | (.scannerError, tail) => (.error 2, tail)
  | (.line line, tail) =>
    let event := readToken line
    match lookup event.1 with
    | none => (.error 3, tail)
    | some spec =>
      match readArgs event.2 spec.args with
      | .error _ => (.error 4, tail)
      | .ok args =>
        let count := (BitVec.ofNat width (args[1]?.getD 0)).toInt.toNat
        let (frames, rest) := if spec.stack then readTextFrames failed count tail else (.ok [], tail)
        match frames with
        | .error err => (.error err, rest)
        | .ok frames =>
          let (payload, rest) := if spec.hasData then readTextPayload failed rest else (.ok none, rest)
          match payload with
          | .error err => (.error err, rest)
          | .ok data => (.ok ⟨version, spec.kind, args ++ frames, data⟩, rest)

theorem textReaderReadEvent_empty (width : Nat) (failed : Bool) (version : UInt32)
    (lookup : List Nat → Option TextEventSpec) :
    textReaderReadEvent width failed version lookup [] = (.error (if failed then 2 else 1), []) := by
  cases failed <;> rfl

theorem textReaderReadEvent_unknown (width : Nat) (failed : Bool) (version : UInt32)
    (lookup : List Nat → Option TextEventSpec) (lines line : List (List Nat))
    (text : List Nat) (scanned : nextLine failed lines = (.line text, line))
    (unknown : lookup (readToken text).1 = none) :
    textReaderReadEvent width failed version lookup lines = (.error 3, line) := by
  simp [textReaderReadEvent, scanned, unknown]

end GoLean.Internal.Trace.Raw
