import GoLean.Go.Doc.RecvString

namespace GoLean.Go.Doc

inductive CustomizeRecvInput where
  | nilFunc
  | rejected (identity : Nat)
  | invalidField
  | live (pointer : Bool) (origPos : Int64) (layers : List Nat) (shared : Nat)

inductive CustomizeRecvResult where
  | nilFunc
  | unchanged (identity : Nat)
  | copied (layers : List Nat) (shared : Nat) (starPos : Option Int64)
      (namePos : Int64) (name recv : List Nat) (level : Int)

/-- Go 1.27.0, src/go/doc/reader.go:697–730. Positions are signed native
64-bit token.Pos values. The layer tags model the new Func, declaration,
receiver list, slice backing and field. The retained metadata tag represents
all unchanged shallow fields. -/
def customizeRecv (input : CustomizeRecvInput) (name : List Nat) (embeddedIsPtr : Bool)
    (level : Int) : Except Unit CustomizeRecvResult :=
  match input with
  | .nilFunc => .ok .nilFunc
  | .rejected identity => .ok (.unchanged identity)
  | .invalidField => .error ()
  | .live originalPointer origPos layers shared =>
    let pointer := !embeddedIsPtr && originalPointer
    let ident := ReceiverExpr.ident (some name)
    let typ := if pointer then ReceiverExpr.star (some ident) else ident
    match recvString typ with
    | none => .error ()
    | some recv =>
      .ok (.copied (layers.map (· + 1)) shared (if pointer then some origPos else none)
        (if pointer then origPos + 1 else origPos) name recv level)

theorem customizeRecv_spec (originalPointer embeddedIsPtr : Bool) (origPos : Int64)
    (layers : List Nat) (shared : Nat) (name : List Nat) (level : Int) :
    customizeRecv (.live originalPointer origPos layers shared) name embeddedIsPtr level =
      if originalPointer && !embeddedIsPtr then
        .ok (.copied (layers.map (· + 1)) shared (some origPos) (origPos + 1) name (42 :: name) level)
      else .ok (.copied (layers.map (· + 1)) shared none origPos name name level) := by
  cases originalPointer <;> cases embeddedIsPtr <;> rfl

theorem customizeRecv_guards (identity : Nat) (name : List Nat) (embeddedIsPtr : Bool)
    (level : Int) :
    customizeRecv .nilFunc name embeddedIsPtr level = .ok .nilFunc ∧
    customizeRecv (.rejected identity) name embeddedIsPtr level = .ok (.unchanged identity) ∧
    customizeRecv .invalidField name embeddedIsPtr level = .error () :=
  ⟨rfl, rfl, rfl⟩

end GoLean.Go.Doc
