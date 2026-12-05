import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.EntryGot

open GoLean.Cmd.Link.Internal.Ld.EntryGot

def main : IO Unit := runTuple fun row => do
  let g :: l :: kind :: value :: textAddr :: aix :: wide :: slot :: length :: reloc :: dynID :: needs :: counter :: input := row
    | throw (IO.userError "expected linker symbol metadata profile")
  let e := entryvalue (input.map Int.toNat) kind.toNat value textAddr (aix = 1)
  let r := addGotSym (wide = 1) slot length.toNat reloc.toNat dynID.toNat (needs = 1) counter.toNat
  return s!"{elfSymForReloc g l}|{e.1}:{e.2}|{r.offset}:{r.length}:{r.relSize}:{r.addend}:{r.info}:{r.dynID}:{r.dynCounter}:{r.dynSize}:{r.dynStringSize}"
