import GoLean.Internal.Trace.Raw.ReadToken
import GoLean.Strconv.ParseIntegers

namespace GoLean.Internal.Trace.Raw

open GoLean.Strconv.ParseIntegers (parseUint)

structure ArgumentResult where
  name : List Nat
  value : Nat
  rest : List Nat
  code : Nat

/-- Go 1.27.0, src/internal/trace/raw/textreader.go:162–177.
Codes represent success, absent token, missing equals, and invalid value. -/
def readArg (line : List Nat) : ArgumentResult :=
  let (token, rest) := readToken line
  if token.isEmpty then ⟨[], 0, line, 1⟩
  else
    let name := token.takeWhile (· != 61)
    match token.drop name.length with
    | [] => ⟨[], 0, line, 2⟩
    | _ :: rawValue =>
      let (value, status) := parseUint 64 rawValue 10 64
      if status == .ok then ⟨name, value, rest, 0⟩ else ⟨name, value, line, 3⟩

theorem readArg_error_rest (line : List Nat) (failed : (readArg line).code ≠ 0) :
    (readArg line).rest = line := by
  generalize h : readToken line = pair
  rcases pair with ⟨token, rest⟩
  by_cases empty : token.isEmpty = true
  · simp [readArg, h, empty]
  · cases suffix : token.drop (token.takeWhile (· != 61)).length with
    | nil => simp [readArg, h, empty, suffix]
    | cons eq raw =>
      generalize parsed : parseUint 64 raw 10 64 = pair
      rcases pair with ⟨value, status⟩
      by_cases ok : (status == .ok) = true
      · simp [readArg, h, empty, suffix, parsed, ok] at failed
      · simp [readArg, h, empty, suffix, parsed, ok]

end GoLean.Internal.Trace.Raw
