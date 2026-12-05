import GoLean.Fmt.ScannerClasses

namespace GoLean.Fmt

structure HexScan where
  input : List Nat
  remaining : Nat
  consumed : Nat := 0
  eof : Bool := false

private def hexRead (state : HexScan) : Option Nat × HexScan :=
  if state.eof || state.remaining == 0 then (none, state)
  else if state.input.isEmpty then (none, { state with eof := true })
  else
    let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString state.input
    (some rune, { state with
      input := state.input.drop width
      consumed := state.consumed + 1
      remaining := state.remaining - 1 })

/-- Go 1.27.0 fmt/scan.go:899–916. Error tags 2 and 3 indicate
unexpected EOF and an illegal second digit, respectively. -/
def ssHexByte (state : HexScan) : Nat × Option Nat × HexScan :=
  let (first, next) := hexRead state
  match first with
  | none => (0, none, next)
  | some high =>
    let (hi, ok) := scanHexDigit high
    if !ok then (0, none, state)
    else
      let (second, after) := hexRead next
      match second with
      | none => (2, none, after)
      | some low =>
        let (lo, valid) := scanHexDigit low
        if valid then (0, some (16*hi.toNat+lo.toNat), after) else (3, none, after)

private def collectHex (state : HexScan) (token : List Nat) :
    Nat → Nat × List Nat × HexScan
  | 0 => (0, token, state)
  | fuel+1 =>
    let (tag, byte, next) := ssHexByte state
    match byte with
    | some b => collectHex next (token ++ [b]) fuel
    | none => (if tag == 0 && token.isEmpty then 4 else tag, token, next)

/-- Go 1.27.0 fmt/scan.go:918–932. Error tags 1 and 4 indicate
direct EOF on the initial probe and an empty resulting token. -/
def ssHexString (state : HexScan) (token : List Nat) : Nat × List Nat × HexScan :=
  let (first, next) := hexRead state
  if first.isNone then (1, token, next)
  else collectHex state token (state.remaining+1)

theorem ssHexByte_limit (data : List Nat) :
    ssHexByte ⟨data, 0, 0, false⟩ = (0, none, ⟨data, 0, 0, false⟩) := rfl

theorem ssHexString_limit (data token : List Nat) :
    ssHexString ⟨data, 0, 0, false⟩ token = (1, token, ⟨data, 0, 0, false⟩) := rfl

end GoLean.Fmt
