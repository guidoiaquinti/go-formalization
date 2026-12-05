import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.SymbolOutput

open GoLean.Cmd.Link.Internal.Ld.OutBufWords (newOutBuf seekSet offset)
open GoLean.Cmd.Link.Internal.Ld.SymbolOutput

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let pos :: symSize :: gen :: firstGap :: secondGap :: start :: blockSize :: count :: padByte :: srcLen :: r := row
    | throw (IO.userError "expected linker symbol output fixture")
  let src := (r.take srcLen.toNat).map Int.toNat
  let other := (r.drop srcLen.toNat).map Int.toNat
  let init := GoLean.Cmd.Link.Internal.Ld.OutBufWords.write (newOutBuf true) [10,11,12,13,14,15]
  let w := writeSym (seekSet init pos) ⟨0, symSize.toNat, src⟩ (gen = 1)
  let sym1 : Symbol := ⟨100+firstGap.toNat, src.length+1, src⟩
  let sym2 : Symbol := ⟨sym1.address+sym1.size+secondGap.toNat, other.length+1, other⟩
  let symbols := [sym1, sym2].take count.toNat
  let code := codeblkPad symbols start.toNat blockSize.toNat [padByte.toNat, 99]
  let data := datblkBytes symbols start.toNat blockSize.toNat
  return s!"{offset w.out}:{bytes w.out.bytes}:{bytes w.window}:{if w.retainsData then 1 else 0}|{code.length}:{bytes code}|{bytes data}"
