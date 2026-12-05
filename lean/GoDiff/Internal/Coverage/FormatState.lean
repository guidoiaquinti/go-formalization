import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.FormatState

open GoLean.Internal.Coverage.Cformat

private def profile (code : Nat) : UnitKey :=
  ⟨0, 1 + code / 16 % 2, 3 + code / 8 % 2, 1 + code / 4 % 2,
    1 + code / 2 % 2, 1 + code % 2, code % 3⟩

private def run : Formatter → List Int → Formatter × Nat
  | state, op :: package :: file :: unit :: count :: rest =>
    let next :=
      if op = 0 then some (setPackage state package.toNat)
      else
        let code := unit.toNat
        addUnit state ⟨file.toNat, code % 3, code % 2 != 0⟩ (profile code) (BitVec.ofInt 32 count)
    let (result, panics) := run (next.getD state) rest
    (result, panics + (if next.isNone then 1 else 0))
  | state, _ => (state, 0)

private def showPackage (name : Nat) (package : Package) : String :=
  let functions := package.functions.map fun f => s!"{f.file},{f.name},{f.literal}"
  let counters := (sortUnits package.functions package.counters).map fun (u, count) =>
    s!"{u.functionID},{u.startLine},{u.endLine},{u.startColumn},{u.endColumn},{u.statements},{u.parent},{count.toNat}"
  s!"{name}:{String.intercalate "/" functions}:{String.intercalate "/" counters}"

def main : IO Unit := runTuple fun row => do
  let mode :: commands := row | throw (IO.userError "expected mode and operations")
  let (state, panics) := run (newFormatter mode.toNat) commands
  let ordered := state.packages.mergeSort fun a b => decide (a.1 ≤ b.1)
  let packages := String.intercalate ";" (ordered.map fun (name, entry) => showPackage name entry)
  return s!"{state.mode},{state.current},{panics} [{packages}]"
