import GoLean.Fmt.BufferWrite
import GoLean.Strconv.Unquote
import GoLean.Unicode.Utf8.DecodeRune

namespace GoLean.Fmt

/-- The state records the token bytes, unread input, and remaining rune limit. -/
structure QuotedScan where
  token : List Nat
  input : List Nat
  limit : Nat
  eof : Bool

private def quoteRead (state : QuotedScan) : Option Nat × QuotedScan :=
  if state.limit == 0 then (none, state)
  else if state.input.isEmpty then (none, { state with eof := true })
  else
    let (rune, width) := GoLean.Unicode.Utf8.decodeRune state.input
    (some rune, { state with input := state.input.drop width, limit := state.limit-1 })

private def quoteBody (state : QuotedScan) (delimiter : Nat) (escaped : Bool) :
    Nat → Nat × List Nat × QuotedScan
  | 0 => (2, [], state)
  | fuel+1 =>
    let (rune, next) := quoteRead state
    match rune with
    | none => (2, [], next)
    | some r =>
      let closed := r == delimiter && !escaped
      let token := if delimiter == 96 && closed then next.token
        else bufferWriteRune next.token r
      let next := { next with token := token }
      if closed then
        if delimiter == 96 then (0, token, next)
        else match GoLean.Strconv.Unquote.unquote token with
          | some result => (0, result, next)
          | none => (4, [], next)
      else quoteBody next delimiter (delimiter == 34 && !escaped && r == 92) fuel

/-- Go 1.27.0 fmt/scan.go:842–880, from an initially non-EOF string reader.
Tags encode success, direct EOF, unexpected EOF, missing quote, and bad escape. -/
def ssQuotedString (input token : List Nat) (limit : Nat) : Nat × List Nat × QuotedScan :=
  let (quote, state) := quoteRead ⟨token, input, limit, false⟩
  match quote with
  | none => (1, [], state)
  | some 96 => quoteBody state 96 false (state.limit+1)
  | some 34 => quoteBody { state with token := token ++ [34] } 34 false (state.limit+1)
  | _ => (3, [], state)

theorem ssQuotedString_limit (input token : List Nat) :
    ssQuotedString input token 0 = (1, [], ⟨token, input, 0, false⟩) := rfl

end GoLean.Fmt
