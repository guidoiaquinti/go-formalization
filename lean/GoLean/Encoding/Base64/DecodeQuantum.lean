namespace GoLean.Encoding.Base64

structure Quantum where
  next : Nat
  count : Nat
  failure : Option Nat
  written : List (Nat × Nat)

private def newline (byte : Nat) : Bool := byte == 10 || byte == 13

private def finish (strict : Bool) (next : Nat) (digits : List Nat)
    (failure : Option Nat) : Quantum :=
  let word := (digits[0]?.getD 0 <<< 18) ||| (digits[1]?.getD 0 <<< 12) |||
    (digits[2]?.getD 0 <<< 6) ||| digits[3]?.getD 0
  let a := (word >>> 16) % 256
  let b := (word >>> 8) % 256
  let c := word % 256
  match digits.length with
  | 4 => ⟨next, 3, failure, [(0,a),(1,b),(2,c)]⟩
  | 3 => if strict && c != 0 then ⟨next, 0, some (next-1), [(1,b)]⟩
         else ⟨next, 2, failure, [(0,a),(1,b)]⟩
  | _ => if strict && (b != 0 || c != 0) then ⟨next, 0, some (next-2), [(0,a)]⟩
         else ⟨next, 1, failure, [(0,a)]⟩

private def afterPadding (strict : Bool) (next : Nat) (digits source : List Nat) : Quantum :=
  let rest := source.dropWhile newline
  let next := next + (source.length - rest.length)
  finish strict next digits (if rest.isEmpty then none else some next)

private def padding (pad : Nat) (strict : Bool) (next : Nat) (digits source : List Nat) : Quantum :=
  if digits.length < 2 then ⟨next, 0, some (next-1), []⟩
  else if digits.length == 2 then
    let rest := source.dropWhile newline
    let next := next + (source.length - rest.length)
    match rest with
    | [] => ⟨next, 0, some next, []⟩
    | b :: tail =>
      if b == pad then afterPadding strict (next+1) digits tail
      else ⟨next, 0, some (next-1), []⟩
  else afterPadding strict next digits source

private def scan (lookup : Nat → Option Nat) (pad : Option Nat) (strict : Bool)
    (next : Nat) (digits : List Nat) : List Nat → Quantum
  | [] =>
    if digits.isEmpty then ⟨next, 0, none, []⟩
    else if digits.length == 1 || pad.isSome then ⟨next, 0, some (next-digits.length), []⟩
    else finish strict next digits none
  | b :: tail =>
    match lookup b with
    | some digit =>
      let extended := digits ++ [digit]
      if extended.length == 4 then finish strict (next+1) extended none
      else scan lookup pad strict (next+1) extended tail
    | none =>
      if newline b then scan lookup pad strict (next+1) digits tail
      else if pad == some b then padding b strict (next+1) digits tail
      else ⟨next+1, 0, some next, []⟩

/-- Go 1.27.0 encoding/base64/base64.go:307–402. Destination writes are
reported separately from the returned count because strict errors can
leave bytes in the destination despite reporting a count of zero. -/
def decodeQuantum (lookup : Nat → Option Nat) (pad : Option Nat) (strict : Bool)
    (source : List Nat) (offset : Nat) : Quantum :=
  scan lookup pad strict offset [] (source.drop offset)

theorem decodeQuantum_empty (lookup : Nat → Option Nat) (pad : Option Nat) (strict : Bool)
    (source : List Nat) :
    (decodeQuantum lookup pad strict source source.length).next = source.length ∧
    (decodeQuantum lookup pad strict source source.length).count = 0 ∧
    (decodeQuantum lookup pad strict source source.length).failure = none := by
  simp [decodeQuantum, scan]

end GoLean.Encoding.Base64
