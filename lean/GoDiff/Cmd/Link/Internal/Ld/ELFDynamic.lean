import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.ELFDynamic

open GoLean.Cmd.Link.Internal.Ld.ELFDynamic

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def relocation : Option Relocation → String
  | none => "-"
  | some r => s!"{r.offset}:{r.size}:{r.addend}"

def main : IO Unit := runTuple fun row => do
  let [wide, little, tag, value, add, target, external, dynID, counter, size, text, library, seen] := row
    | throw (IO.userError "expected ELF dynamic metadata fixture")
  let a := elfWriteDynent [42] (wide = 1) (little = 1) tag.toNat value.toNat
  let (b, r) := elfWriteDynentSymPlus [42] (wide = 1) (little = 1) tag.toNat add
  let d := addDynsym (wide = 1) (little = 1) target.toNat (external = 1) dynID counter.toNat
    size.toNat text.toNat (library = 1) (seen = 1)
  return s!"{bytes a}|{bytes b}:{relocation (some r)}|{d.dynID}:{d.counter}:{d.errorCount}:{bytes d.symbol}:{bytes d.strings}:{bytes d.entries}:{relocation d.relocation}"
