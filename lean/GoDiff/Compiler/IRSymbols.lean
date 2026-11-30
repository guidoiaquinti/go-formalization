import GoLean.Compiler.IRSymbols
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.IRSymbols

private def opt (id : Int) : Symbol := if id == 0 then none else some id.toNat
private def wire (symbol : Symbol) := toString (symbol.getD 0)

def main : IO Unit := runTuple fun row => do
  let [branch,label,ident,name,replacement,func,selector,field] := row |
    throw (IO.userError "expected stored IR symbol identities")
  let name : NameMetadata := ⟨opt name,-17,2⟩
  let other : NameMetadata := ⟨opt func,4,7⟩
  let field : FieldMetadata := ⟨opt field⟩
  let updated := setNameSymbol name (opt replacement)
  return s!"{wire (branchSymbol (opt branch))}|{wire (labelSymbol (opt label))}|{wire (identSymbol (opt ident))}|{wire (nameSymbol name)}|{wire (nameSymbol updated)}:{updated.offset}:{updated.classCode}|{wire (funcSymbol other)}:{wire (funcSymbol updated)}|{wire (selectorSymbol ⟨opt selector,field⟩)}|{wire (structKeySymbol field)}"
