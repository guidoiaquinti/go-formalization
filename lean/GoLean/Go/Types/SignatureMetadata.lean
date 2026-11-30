namespace GoLean.Go.Types.SignatureMetadata

structure Signature where
  identity : Nat
  receiver : Option Nat
  typeParameters : Option Nat
  receiverTypeParameters : Option Nat
  parameters : Option Nat
  results : Option Nat
  variadic : Bool

/-- The outer Option projects Go's nil receiver panic for field access. -/
def recv (s : Option Signature) : Option (Option Nat) := s.map (·.receiver)
def typeParams (s : Option Signature) : Option (Option Nat) := s.map (·.typeParameters)
def recvTypeParams (s : Option Signature) : Option (Option Nat) := s.map (·.receiverTypeParameters)
def params (s : Option Signature) : Option (Option Nat) := s.map (·.parameters)
def results (s : Option Signature) : Option (Option Nat) := s.map (·.results)
def variadic (s : Option Signature) : Option Bool := s.map (·.variadic)

/-- The reflected Type is tagged as a Signature even when its pointer is nil. -/
inductive SignatureType where
  | signature (identity : Option Nat)

def underlying (s : Option Signature) : SignatureType :=
  .signature (s.map (·.identity))

theorem recv_identity (s : Signature) : recv (some s) = some s.receiver := rfl
theorem typeParams_identity (s : Signature) : typeParams (some s) = some s.typeParameters := rfl
theorem recvTypeParams_identity (s : Signature) :
    recvTypeParams (some s) = some s.receiverTypeParameters := rfl
theorem params_identity (s : Signature) : params (some s) = some s.parameters := rfl
theorem results_identity (s : Signature) : results (some s) = some s.results := rfl
theorem variadic_value (s : Signature) : variadic (some s) = some s.variadic := rfl
theorem underlying_identity (s : Option Signature) :
    underlying s = .signature (s.map (·.identity)) := rfl

end GoLean.Go.Types.SignatureMetadata
