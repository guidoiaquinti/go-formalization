import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NamedCleanup

open GoLean.Go.Types.NamedCleanup

private def field (code : Int) : Option Nat :=
  if code < 0 then none else some code.toNat

private def observation (out : Outcome) : String :=
  let s := out.state
  let underlying := s.underlying.elim "-1" toString
  let loaded := out.loadedWithChecker.elim "-1" (fun present => if present then "1" else "0")
  s!"{s.attached} {s.flags.toNat} {underlying} {loaded}"

def main : IO Unit := runTuple fun row => do
  let [attached, instantiated, underlying, flags, loader, rhs] := row
    | throw (IO.userError "expected initial named state and RHS")
  let before : State := ⟨attached == 1, instantiated == 1, field underlying,
    ← wordInput 32 flags, loader == 1⟩
  let first := cleanup before (field rhs)
  return observation first ++ ";" ++ observation (cleanup first.state (field rhs))
