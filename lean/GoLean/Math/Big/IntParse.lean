import Lean

namespace GoLean.Math.Big.IntParse

-- Go 1.27.0 math/big/intconv.go:195–225, strings.Reader behavior.
def scanSign : List Nat → Bool × String × List Nat
  | [] => (false, "EOF", [])
  | 43 :: rest => (false, "", rest)
  | 45 :: rest => (true, "", rest)
  | bytes => (false, "", bytes)

structure Natural where
  value : Nat
  base : Nat
  count : Nat
  error : String
  remaining : List Nat
  deriving Inhabited

private def digit (base c : Nat) : Nat :=
  if c ≥ 48 && c ≤ 57 then c - 48
  else if c ≥ 97 && c ≤ 122 then c - 97 + 10
  else if c ≥ 65 && c ≤ 90 then c - 65 + (if base ≤ 36 then 10 else 36)
  else 63

private inductive Previous where
  | other | digit | separator
  deriving BEq

private def accumulate (base : Nat) (allowSeparator : Bool) :
    List Nat → Nat → Nat → Previous → Bool → Nat × Nat × Bool × List Nat
  | [], value, count, prev, bad => (value, count, bad || prev == .separator, [])
  | c :: rest, value, count, prev, bad =>
    if c == 95 && allowSeparator then
      accumulate base allowSeparator rest value count .separator (bad || prev != .digit)
    else
      let d := digit base c
      if d < base then
        accumulate base allowSeparator rest (value * base + d) (count + 1) .digit bad
      else
        (value, count, bad || prev == .separator, c :: rest)

private def prefixMode (base : Nat) (bytes : List Nat) : Nat × Bool × Bool × List Nat :=
  if base != 0 then (base, false, false, bytes)
  else match bytes with
  | 48 :: c :: rest =>
    if c == 98 || c == 66 then (2, false, true, rest)
    else if c == 111 || c == 79 then (8, false, true, rest)
    else if c == 120 || c == 88 then (16, false, true, rest)
    else (8, true, true, c :: rest)
  | _ => (10, false, false, bytes)

-- Go 1.27.0 math/big/natconv.go:109–289, integral branch.
-- Per-digit arithmetic abstracts storage and chunk packing.
def natScan (base : Nat) (bytes : List Nat) : Natural :=
  let (actual, oldOctal, leadingZero, rest) := prefixMode base bytes
  let (value, count, bad, remaining) :=
    accumulate actual (base == 0) rest 0 0 (if leadingZero then .digit else .other) false
  let error := if bad then "'_' must separate successive digits" else ""
  if count == 0 then
    if oldOctal then ⟨0, 10, 1, error, remaining⟩
    else ⟨0, actual, 0, "number has no digits", remaining⟩
  else ⟨value, actual, count, error, remaining⟩

structure Signed where
  value : Option Int
  base : Nat
  error : String
  remaining : List Nat

def intScan (base : Nat) (bytes : List Nat) : Signed :=
  let (negative, signError, rest) := scanSign bytes
  if signError != "" then ⟨none, 0, signError, rest⟩
  else
    let n := natScan base rest
    let magnitude := Int.ofNat n.value
    let result := if negative then -magnitude else magnitude
    ⟨if n.error == "" then some result else none, n.base, n.error, n.remaining⟩

-- Go 1.27.0 math/big/int.go:582–598.
def setFromScanner (base : Nat) (bytes : List Nat) : Option Int × List Nat :=
  let s := intScan base bytes
  match s.value, s.remaining with
  | none, _ => (none, s.remaining)
  | some value, [] => (some value, [])
  | some _, _ :: trailing => (none, trailing)

def setString (base : Nat) (bytes : List Nat) : Option Int :=
  (setFromScanner base bytes).1

theorem scanSignMinus (rest : List Nat) :
    scanSign (45 :: rest) = (true, "", rest) := rfl

theorem leadingOctalZero : (natScan 0 [48, 56]).base = 10 ∧
    (natScan 0 [48, 56]).remaining = [56] := by decide

theorem intScanNegativeZero : (intScan 10 [45, 48]).value = some 0 := rfl

theorem setFromScannerReadsOneExtra :
    setFromScanner 10 [49, 120, 121] = (none, [121]) := rfl

theorem setStringHexSeparator : setString 0 [48, 120, 95, 70] = some 15 := rfl

end GoLean.Math.Big.IntParse
