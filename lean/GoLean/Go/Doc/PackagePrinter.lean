namespace GoLean.Go.Doc

structure PrinterConfig where
  headingLevel : Int
  hasHeadingID : Bool
  hasDocLinkURL : Bool
  docLinkBaseURL : String
  textPrefix : String
  textCodePrefix : String
  textWidth : Int

structure PrinterAllocation where
  identity : Nat
  config : PrinterConfig

/-- Go 1.27.0, src/go/doc/doc.go:358–362. The receiver is ignored.
A monotonically increasing token represents each fresh allocation. -/
def packagePrinter (_ : Option Nat) (next : Nat) : PrinterAllocation × Nat :=
  (⟨next, ⟨0, false, false, "", "", "", 0⟩⟩, next + 1)

theorem packagePrinter_zero (receiver : Option Nat) (next : Nat) :
    (packagePrinter receiver next).1.config = ⟨0, false, false, "", "", "", 0⟩ := rfl

theorem packagePrinter_fresh (first second : Option Nat) (next : Nat) :
    let a := packagePrinter first next
    let b := packagePrinter second a.2
    a.1.identity ≠ b.1.identity := Nat.ne_of_lt (Nat.lt_succ_self next)

end GoLean.Go.Doc
