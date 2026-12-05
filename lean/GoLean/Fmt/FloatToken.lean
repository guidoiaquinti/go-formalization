namespace GoLean.Fmt

structure FloatTokenState where
  input : List Nat
  token : List Nat
  limit : Nat
  eof : Bool

private def takeFloatByte (state : FloatTokenState) (alphabet : String) : Bool × FloatTokenState :=
  if state.eof || state.limit == 0 then (false, state)
  else
    match state.input with
    | [] => (false, { state with eof := true })
    | byte :: rest =>
      if alphabet.toUTF8.data.contains (UInt8.ofNat byte) then
        (true, ⟨rest, state.token ++ [byte], state.limit-1, false⟩)
      else (false, state)

private def takeFloatSequence (state : FloatTokenState) : List String → Bool × FloatTokenState
  | [] => (true, state)
  | alphabet :: rest =>
    let (ok, next) := takeFloatByte state alphabet
    if ok then takeFloatSequence next rest else (false, next)

private def takeFloatDigits (alphabet : String) (state : FloatTokenState) : Nat → FloatTokenState
  | 0 => state
  | fuel+1 =>
    let (ok, next) := takeFloatByte state alphabet
    if ok then takeFloatDigits alphabet next fuel else next

/-- Go 1.27.0 fmt/scan.go:702–737. Every accepted rune is ASCII. Other
bytes remain unread, even if a tentative special-value prefix was consumed. -/
def ssFloatToken (input : List Nat) (limit : Nat) (eof : Bool) : FloatTokenState := Id.run do
  let (nan, state) := takeFloatSequence ⟨input, [], limit, eof⟩ ["nN", "aA", "nN"]
  if nan then return state
  let (_, state) := takeFloatByte state "+-"
  let (inf, state) := takeFloatSequence state ["iI", "nN", "fF"]
  if inf then return state
  let (hex, state) := takeFloatSequence state ["0", "xX"]
  let digits := if hex then "0123456789aAbBcCdDeEfF_" else "0123456789_"
  let exponent := if hex then "pP" else "eEpP"
  let state := takeFloatDigits digits state (state.limit+1)
  let (point, state) := takeFloatByte state "."
  let state := if point then takeFloatDigits digits state (state.limit+1) else state
  let (exp, state) := takeFloatByte state exponent
  if !exp then return state
  let (_, state) := takeFloatByte state "+-"
  return takeFloatDigits "0123456789_" state (state.limit+1)

theorem ssFloatToken_limit (input : List Nat) (eof : Bool) :
    ssFloatToken input 0 eof = ⟨input, [], 0, eof⟩ := by
  cases eof <;> rfl

/-- Go 1.27.0 fmt/scan.go:743–760. Captures the component tokens,
syntax-error flag, and scanner state at return or panic. -/
def ssComplexTokens (input : List Nat) (limit : Nat) (eof : Bool) :
    Bool × List Nat × List Nat × FloatTokenState := Id.run do
  let (parenthesized, initial) := takeFloatByte ⟨input, [58], limit, eof⟩ "("
  let real := ssFloatToken initial.input initial.limit initial.eof
  let (signed, sign) := takeFloatByte { real with token := [] } "+-"
  if !signed then return (true, [], [], sign)
  let imag := ssFloatToken sign.input sign.limit sign.eof
  let (unit, state) := takeFloatByte imag "i"
  if !unit then return (true, [], [], state)
  let (closed, state) := if parenthesized then takeFloatByte state ")" else (true, state)
  if !closed then return (true, [], [], state)
  return (false, real.token, sign.token ++ imag.token, state)

theorem ssComplexTokens_limit (input : List Nat) (eof : Bool) :
    ssComplexTokens input 0 eof = (true, [], [], ⟨input, [], 0, eof⟩) := by
  cases eof <;> rfl

end GoLean.Fmt
