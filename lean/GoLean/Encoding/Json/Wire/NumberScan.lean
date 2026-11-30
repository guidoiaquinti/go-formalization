namespace GoLean.Encoding.Json.Wire.NumberScan

private def digit (byte : Nat) : Bool := 48 ≤ byte && byte ≤ 57

private def digitsEnd (input : List Nat) (start : Nat) : Nat :=
  start + ((input.drop start).takeWhile digit).length

private def byteAt (input : List Nat) (position : Nat) : Nat := input[position]?.getD 256

/-- Go 1.27.0 encoding/json/internal/jsonwire/decode.go:426–447. -/
def consumeSimpleNumber (input : List Nat) : Nat :=
  let first := byteAt input 0
  let n := if first == 48 then 1 else if digit first then digitsEnd input 1 else 0
  if [46, 101, 69].contains (byteAt input n) then 0 else n

inductive Status where
  | ok
  | eof
  | invalid
  deriving DecidableEq

structure Scan where
  position : Nat
  state : Nat
  status : Status
  deriving DecidableEq

private def exponent (input : List Nat) (position state : Nat) : Scan :=
  if [101, 69].contains (byteAt input position) then
    let next := position + 1
    let start := if [43, 45].contains (byteAt input next) then next + 1 else next
    if input.length ≤ start then ⟨position, 5, .eof⟩
    else if digit (byteAt input start) then ⟨digitsEnd input start, 6, .ok⟩
    else ⟨start, state, .invalid⟩
  else ⟨position, state, .ok⟩

private def fractional (input : List Nat) (position state : Nat) : Scan :=
  if byteAt input position == 46 then
    let start := position + 1
    if input.length ≤ start then ⟨position, 3, .eof⟩
    else if digit (byteAt input start) then exponent input (digitsEnd input start) 4
    else ⟨start, state, .invalid⟩
  else exponent input position state

private def integer (input : List Nat) (position state : Nat) : Scan :=
  let start := if byteAt input 0 == 45 then position + 1 else position
  let first := byteAt input start
  if input.length ≤ start then ⟨position, 1, .eof⟩
  else if first == 48 then fractional input (start + 1) 3
  else if digit first then fractional input (digitsEnd input start) 2
  else ⟨start, state, .invalid⟩

private def continuation (input : List Nat) (position state : Nat) : Scan :=
  match state with
  | 0 | 1 => integer input position state
  | 3 => fractional input position state
  | 5 => exponent input position state
  | _ => ⟨position, state, .ok⟩

/-- Go 1.27.0 encoding/json/internal/jsonwire/decode.go:472–551.
Uses the pinned integer, fractional and exponent cursor states. -/
def consumeNumberResumable (input : List Nat) (position state : Nat) : Scan :=
  if [2, 4, 6].contains state then
    let n := digitsEnd input position
    if input.length ≤ n then ⟨n, state, .ok⟩
    else continuation input n (state + 1)
  else continuation input position state

/-- Go 1.27.0 encoding/json/internal/jsonwire/decode.go:465–468. -/
def consumeNumber (input : List Nat) : Nat × Status :=
  let scan := consumeNumberResumable input 0 0
  (scan.position, scan.status)

theorem consumeSimpleNumber_leadingZero :
    consumeSimpleNumber [48, 49] = 1 := by decide

theorem consumeNumber_truncatedFraction :
    consumeNumber [49, 50, 46] = (2, .eof) := by decide

theorem consumeNumberResumable_signedExponent :
    consumeNumberResumable [48, 69, 45, 49, 93] 1 5 = ⟨4, 6, .ok⟩ := by decide

end GoLean.Encoding.Json.Wire.NumberScan
