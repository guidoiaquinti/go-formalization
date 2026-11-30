import GoLean.Encoding.Json.Wire.Lexical

namespace GoLean.Encoding.Json.DecoderEOF

inductive Result where
  | endOfInput
  | data
  | readError
  deriving BEq, DecidableEq

-- Positions count skipped bytes from the supplied starting position. The caller
-- adds the absolute starting offset so buffer compaction does not affect it.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L238-L252
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L839-L854
def consumeWhitespace (bytes : List Nat) (reads : List (List Nat × Nat)) : Nat × Result :=
  let skipped := Wire.consumeWhitespace bytes
  if skipped < bytes.length then (skipped, .data)
  else match reads with
  | [] => (skipped, .endOfInput)
  | (next, err) :: rest =>
    if !next.isEmpty || err == 0 then
      let (more, result) := consumeWhitespace next rest
      (skipped + more, result)
    else if err == 1 then (skipped, .endOfInput)
    else (skipped, .readError)

private def scan (bytes : List Nat) (reads : List (List Nat × Nat)) : Result :=
  (consumeWhitespace bytes reads).2

-- The input bytes start at prevEnd.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L800-L854
def atEOF (bytes : List Nat) (reads : List (List Nat × Nat)) : Bool :=
  scan bytes reads == .endOfInput

def checkEOF (bytes : List Nat) (reads : List (List Nat × Nat)) : Result :=
  scan bytes reads

inductive CheckError where
  | trailingData (offset : Nat)
  | readError

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L810-L820
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/errors.go#L74-L83
def checkEOFAt (base pos : Nat) (buffer : List Nat) (reads : List (List Nat × Nat)) :
    Option CheckError :=
  let (skipped, result) := consumeWhitespace (buffer.drop pos) reads
  match result with
  | .endOfInput => none
  | .data => some (.trailingData (base + pos + skipped))
  | .readError => some .readError

theorem atEOF_agrees (bytes : List Nat) (reads : List (List Nat × Nat)) :
    atEOF bytes reads = true ↔ checkEOF bytes reads = .endOfInput := by
  unfold atEOF checkEOF
  cases scan bytes reads <;> decide

theorem checkEOF_readError (rest : List (List Nat × Nat)) :
    checkEOF [] (([], 2) :: rest) = .readError := rfl

theorem checkEOF_ignoresAccompanyingError (rest : List (List Nat × Nat)) :
    checkEOF [] (([120], 2) :: rest) = .data := by
  cases rest <;> rfl

theorem consumeWhitespace_bufferedData (bytes : List Nat) (reads : List (List Nat × Nat))
    (h : Wire.consumeWhitespace bytes < bytes.length) :
    consumeWhitespace bytes reads = (Wire.consumeWhitespace bytes, .data) := by
  cases reads <;> simp [consumeWhitespace, h]

theorem checkEOFAt_trailingOffset (base pos skipped : Nat) (buffer : List Nat)
    (reads : List (List Nat × Nat))
    (h : consumeWhitespace (buffer.drop pos) reads = (skipped, .data)) :
    checkEOFAt base pos buffer reads = some (.trailingData (base + pos + skipped)) := by
  simp [checkEOFAt, h]

end GoLean.Encoding.Json.DecoderEOF
