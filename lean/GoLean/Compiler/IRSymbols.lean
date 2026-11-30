namespace GoLean.Compiler.IRSymbols

abbrev Symbol := Option Nat

structure NameMetadata where
  sym : Symbol
  offset : Int
  classCode : Nat
  deriving DecidableEq

structure FieldMetadata where
  sym : Symbol

structure SelectorMetadata where
  sel : Symbol
  selection : FieldMetadata

def branchSymbol (label : Symbol) : Symbol := label
def labelSymbol (label : Symbol) : Symbol := label
def identSymbol (sym : Symbol) : Symbol := sym
def nameSymbol (name : NameMetadata) : Symbol := name.sym
def setNameSymbol (name : NameMetadata) (value : Symbol) : NameMetadata := {name with sym := value}
def funcSymbol (name : NameMetadata) : Symbol := nameSymbol name
def selectorSymbol (selector : SelectorMetadata) : Symbol := selector.sel
def structKeySymbol (field : FieldMetadata) : Symbol := field.sym

theorem branchSymbol_absent : branchSymbol none = none := rfl
theorem labelSymbol_preserves (id : Nat) : labelSymbol (some id) = some id := rfl
theorem identSymbol_preserves (id : Nat) : identSymbol (some id) = some id := rfl
theorem nameSymbol_stored (s : Symbol) (offset : Int) (code : Nat) :
    nameSymbol ⟨s,offset,code⟩ = s := rfl
theorem setNameSymbol_only (s next : Symbol) (offset : Int) (code : Nat) :
    setNameSymbol ⟨s,offset,code⟩ next = ⟨next,offset,code⟩ := rfl
theorem funcSymbol_live (name : NameMetadata) (next : Symbol) :
    funcSymbol (setNameSymbol name next) = next := rfl
theorem selectorSymbol_precedence (symbol : Symbol) (field : FieldMetadata) :
    selectorSymbol ⟨symbol,field⟩ = symbol := rfl
theorem structKeySymbol_field (symbol : Symbol) : structKeySymbol ⟨symbol⟩ = symbol := rfl

end GoLean.Compiler.IRSymbols
