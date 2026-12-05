import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.MachoTables

open GoLean.Cmd.Link.Internal.Ld.MachoTables

private def render (values : List Nat) : String :=
  "[" ++ String.intercalate "," (values.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let [wide, dynamic, locals, exports, imports, base, plt, got, addr, sectionIndex] := row
    | throw (IO.userError "expected Mach-O symbol table fixture")
  let width := if wide = 1 then 8 else 4
  let symbols : List Symbol :=
    ([⟨"local·entry", addr.toNat, 7, false, false, false, false⟩,
      ⟨"writable", addr.toNat+1, sectionIndex.toNat, false, dynamic = 1, false, false⟩].take locals.toNat) ++
    ([⟨"static", addr.toNat+2, sectionIndex.toNat, false, false, true, false⟩,
      ⟨"dynamic", addr.toNat+3, sectionIndex.toNat, false, false, false, true⟩].take exports.toNat) ++
    ([⟨"imported", 0, 0, true, false, false, false⟩,
      ⟨"host", 0, 0, true, false, false, false⟩,
      ⟨"undefined", 0, 0, true, false, false, false⟩].take imports.toNat)
  let (table, strings) := machosymtab width symbols
  let load := machodysymtab locals.toNat exports.toNat imports.toNat base.toNat table.length plt.toNat got.toNat
  return s!"{render table}|{render strings}|11:{render load}"
