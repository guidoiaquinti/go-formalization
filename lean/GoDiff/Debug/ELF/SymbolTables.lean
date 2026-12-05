import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.SymbolTables

open GoLean.Debug.ELF.SymbolTables

private def render : Except String (List Symbol) → String
  | .error e => "!" ++ e
  | .ok syms =>
    let rows := syms.map fun s =>
      let name := String.fromUTF8! (ByteArray.mk (s.name.map UInt8.ofNat).toArray)
      s!"{name}:{s.info}:{s.other}:{s.sectionIndex}:{s.value}:{s.size}"
    "[" ++ String.intercalate "," rows ++ "]"

def main : IO Unit := runTuple fun row => do
  let wide :: little :: staticCount :: dynamicCount :: rest := row
    | throw (IO.userError "expected ELF symbol tables")
  let static := if staticCount < 0 then none else some ((rest.take staticCount.toNat).map Int.toNat)
  let rest := rest.drop staticCount.toNat
  let dynamic := if dynamicCount < 0 then none else some ((rest.take dynamicCount.toNat).map Int.toNat)
  let strings := (rest.drop dynamicCount.toNat).map Int.toNat
  return render (symbols (wide = 1) (little = 1) static strings) ++
    " | " ++ render (dynamicSymbols (wide = 1) (little = 1) dynamic strings)
