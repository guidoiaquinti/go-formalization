namespace GoLean.Go.Doc

inductive ParserMethod where
  | lookupPackage
  | lookupSym
  deriving DecidableEq

/-- A method value stores the receiver and which method to invoke. The
binding itself does not inspect the receiver. -/
structure ParserBinding where
  receiver : Option Nat
  method : ParserMethod

structure ParserAllocation where
  identity : Nat
  words : Option (List (String × String))
  lookupPackage : ParserBinding
  lookupSym : ParserBinding

/-- Go 1.27.0, src/go/doc/doc.go:347–352. The lookup functions are bound
method values even if the package pointer is nil. -/
def packageParser (receiver : Option Nat) (next : Nat) : ParserAllocation × Nat :=
  (⟨next, none, ⟨receiver, .lookupPackage⟩, ⟨receiver, .lookupSym⟩⟩, next + 1)

theorem packageParser_config (receiver : Option Nat) (next : Nat) :
    let parser := (packageParser receiver next).1
    parser.words = none ∧
      parser.lookupPackage = ⟨receiver, .lookupPackage⟩ ∧
      parser.lookupSym = ⟨receiver, .lookupSym⟩ := ⟨rfl, rfl, rfl⟩

theorem packageParser_fresh (first second : Option Nat) (next : Nat) :
    let a := packageParser first next
    let b := packageParser second a.2
    a.1.identity ≠ b.1.identity := Nat.ne_of_lt (Nat.lt_succ_self next)

/-- The two pinned lookup bodies read receiver fields when invoked. A nil
receiver can therefore be bound, while invoking either binding panics.
Other lookup outcomes are delegated to the supplied method projection. -/
def invokeParser (binding : ParserBinding) (observe : Nat → ParserMethod → α) : Option α :=
  binding.receiver.map fun receiver => observe receiver binding.method

theorem packageParser_delegates (receiver : Option Nat) (next : Nat)
    (observe : Nat → ParserMethod → α) :
    let parser := (packageParser receiver next).1
    invokeParser parser.lookupPackage observe =
      receiver.map (fun identity => observe identity .lookupPackage) ∧
    invokeParser parser.lookupSym observe =
      receiver.map (fun identity => observe identity .lookupSym) := ⟨rfl, rfl⟩

end GoLean.Go.Doc
