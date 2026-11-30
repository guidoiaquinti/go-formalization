import GoLean.Internal.Strconv.FloatDeps

namespace GoLean.Internal.Strconv

private def asciiLower (byte : Nat) : Nat :=
  if 65 ≤ byte ∧ byte ≤ 90 then byte + 32 else byte

/-- Go 1.27.0 internal/strconv/atof.go:29–41.
Folds only ASCII capitals in the first argument. -/
def commonPrefixLenIgnoreCase : List Nat → List Nat → Nat
  | byte :: input, expected :: suffix =>
    if asciiLower byte == expected then 1 + commonPrefixLenIgnoreCase input suffix else 0
  | _, _ => 0

private def infPrefix : List Nat := [105, 110, 102, 105, 110, 105, 116, 121]
private def nanPrefix : List Nat := [110, 97, 110]

private def failure : RawFloat 64 × Nat × Bool := (float64frombits 0, 0, false)

private def infinity (input : List Nat) (sign : Int) (signWidth : Nat) :
    RawFloat 64 × Nat × Bool :=
  let matched := commonPrefixLenIgnoreCase input infPrefix
  let consumed := if 3 < matched ∧ matched < 8 then 3 else matched
  if consumed == 3 || consumed == 8 then (inf sign, signWidth + consumed, true) else failure

/-- Go 1.27.0 internal/strconv/atof.go:48–78 and deps.go:18–30. -/
def special (input : List Nat) : RawFloat 64 × Nat × Bool :=
  match input with
  | [] => failure
  | lead :: rest =>
    if lead == 43 || lead == 45 then
      infinity rest (if lead == 45 then -1 else 1) 1
    else if lead == 105 || lead == 73 then
      infinity input 1 0
    else if (lead == 110 || lead == 78) && commonPrefixLenIgnoreCase input nanPrefix == 3 then
      (nan, 3, true)
    else failure

theorem commonPrefixLenIgnoreCase_zip (input expected : List Nat) :
    commonPrefixLenIgnoreCase input expected =
      ((input.zip expected).takeWhile (fun pair => asciiLower pair.1 == pair.2)).length := by
  induction input generalizing expected with
  | nil => cases expected <;> rfl
  | cons head rest ih =>
    cases expected with
    | nil => rfl
    | cons letter suffix =>
      by_cases matchHead : asciiLower head == letter
      · simp [commonPrefixLenIgnoreCase, matchHead, ih, Nat.add_comm]
      · simp [commonPrefixLenIgnoreCase, matchHead]

theorem special_partialInfinity (tail : List Nat) :
    special ([45, 73, 110, 70, 105, 110, 33] ++ tail) = (inf (-1), 4, true) := rfl

theorem special_signedNaN (tail : List Nat) :
    special ([43, 78, 97, 78] ++ tail) = (float64frombits 0, 0, false) := rfl

end GoLean.Internal.Strconv
