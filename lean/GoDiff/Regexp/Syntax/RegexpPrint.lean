import GoLean.Regexp.Syntax.RegexpPrint
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.RegexpPrint
open GoLean.Regexp.Syntax.TreeMetadata (Node)

private def wire (data : Bytes) : String := String.intercalate "," (data.map toString)

private def showMap : FlagMap → String
  | none => "-"
  | some values => String.intercalate "," (values.toList.map fun value =>
    match value with | none => "_" | some f => toString f.toNat)

private def decodeNodes : Nat → List Int → List Node
  | 0, _ => []
  | count+1, op :: flag :: lo :: hi :: nameCount :: runeCount :: childCount :: rest =>
    let name := (rest.take nameCount.toNat).map Int.toNat
    let rest := rest.drop nameCount.toNat
    let runes := rest.take runeCount.toNat
    let rest := rest.drop runeCount.toNat
    let children := rest.take childCount.toNat
    let next := rest.drop childCount.toNat
    ⟨op.toNat, flag.toNat, runes, children, lo, hi, 0, name⟩ :: decodeNodes count next
  | _, _ => []

def main : IO Unit := runTuple fun row => do
  let rune :: force :: root :: start :: last :: flags :: writeFlags :: active ::
    initialId :: initialFlags :: count :: raw := row | throw (IO.userError "expected regexp print row")
  let nodes := (decodeNodes count.toNat raw).toArray
  let entry := if initialId < 0 then Array.replicate count.toNat none
      else (Array.replicate count.toNat none).set! initialId.toNat (some (BitVec.ofInt 8 initialFlags))
  let map : FlagMap := if active == 0 then none else some entry
  let spans := addSpan nodes.size start.toNat last.toNat (BitVec.ofInt 8 flags) map
  let inferred := calcFlags nodes root.toNat map
  return String.intercalate "|" [wire (escape [112,58] rune (force != 0)), showMap spans,
    s!"{inferred.must.toNat};{inferred.cant.toNat};{showMap inferred.spans}",
    wire (writeRegexp [112,58] nodes root.toNat (BitVec.ofInt 8 writeFlags) map),
    wire (regexpString nodes root.toNat)]
