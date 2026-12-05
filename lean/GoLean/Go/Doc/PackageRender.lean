import GoLean.Go.Doc.PackageParser
import GoLean.Go.Doc.PackagePrinter

namespace GoLean.Go.Doc

inductive RenderMode where
  | html
  | markdown
  | text

abbrev ParseComment (α : Type) := ParserAllocation → List UInt8 → Option α
abbrev RenderComment (α : Type) := RenderMode → PrinterAllocation → α → Option (List UInt8)

/-- Go 1.27.0, src/go/doc/doc.go:369–391. Evaluation constructs the method
receiver (a fresh default printer), then parses with a new parser bound to
the package, then dispatches to the selected printer method. None projects
a panic in one of the delegate calls. -/
private def packageRender (mode : RenderMode) (receiver : Option Nat) (next : Nat)
    (text : List UInt8) (parse : ParseComment α) (render : RenderComment α) :
    Option (List UInt8) := do
  let (printer, next) := packagePrinter receiver next
  let (parser, _) := packageParser receiver next
  let document ← parse parser text
  render mode printer document

def packageHTML {α : Type} := packageRender (α := α) .html
def packageMarkdown {α : Type} := packageRender (α := α) .markdown
def packageText {α : Type} := packageRender (α := α) .text

theorem packageHTML_composition (receiver : Option Nat) (next : Nat) (text : List UInt8)
    (parse : ParseComment α) (render : RenderComment α) :
    packageHTML receiver next text parse render =
      (parse (packageParser receiver (next + 1)).1 text).bind
        (render .html (packagePrinter receiver next).1) := rfl

theorem packageMarkdown_composition (receiver : Option Nat) (next : Nat) (text : List UInt8)
    (parse : ParseComment α) (render : RenderComment α) :
    packageMarkdown receiver next text parse render =
      (parse (packageParser receiver (next + 1)).1 text).bind
        (render .markdown (packagePrinter receiver next).1) := rfl

theorem packageText_composition (receiver : Option Nat) (next : Nat) (text : List UInt8)
    (parse : ParseComment α) (render : RenderComment α) :
    packageText receiver next text parse render =
      (parse (packageParser receiver (next + 1)).1 text).bind
        (render .text (packagePrinter receiver next).1) := rfl

end GoLean.Go.Doc
