import GoLean.Go.Types.SignatureMetadata
import GoLean.Go.Types.BindAndList

namespace GoLean.Go.Types.NewSignature

open GoLean.Go.Types.SignatureMetadata

inductive VariadicTerm where
  | unknown
  | unsupported
  | slice (identity : Nat)

inductive Problem where
  | missingParameter
  | invalidVariadicType
  deriving BEq

private def scanVariadic : List VariadicTerm → Option Nat → Option Nat
  | [], current => current
  | .unknown :: _, current => current
  | .unsupported :: rest, none => scanVariadic rest none
  | .unsupported :: _, some _ => none
  | .slice candidate :: rest, none => scanVariadic rest (some candidate)
  | .slice candidate :: rest, some current =>
    if candidate == current then scanVariadic rest (some current) else none

/-- Go 1.27.0 src/go/types/signature.go:58–60 and 76–127.
String terms carry the converted byte-slice identity. The pinned validator
uses the same nil slice to denote an unsupported term and an unset accumulator. -/
def newSignature (recv params results : Option Nat) (variadic : Bool)
    (lastTerms : List VariadicTerm) : Except Problem Signature :=
  if variadic && params.isNone then .error .missingParameter
  else if variadic && (scanVariadic lastTerms none).isNone then .error .invalidVariadicType
  else .ok ⟨0, recv, none, none, params, results, variadic⟩

theorem newSignature_nonVariadic (recv params results : Option Nat) (lastTerms : List VariadicTerm) :
    newSignature recv params results false lastTerms =
      .ok ⟨0, recv, none, none, params, results, false⟩ := rfl

theorem newSignature_orderSensitive (recv results : Option Nat) (params slice : Nat) :
    newSignature recv (some params) results true [.unsupported, .slice slice] =
      .ok ⟨0, recv, none, none, some params, results, true⟩ ∧
    newSignature recv (some params) results true [.slice slice, .unsupported] =
      .error .invalidVariadicType := ⟨rfl, rfl⟩

structure TypedResult where
  outcome : String
  indices : List Int
  signature : Option Signature
  receiverTypes : List Nat
  types : List Nat

/-- Go 1.27.0 src/go/types/signature.go:76–127. Validation precedes
receiver and ordinary parameter binding. The post-state retains writes
that preceded a binding failure. -/
def newSignatureType (recv params results : Option Nat) (variadic : Bool)
    (lastTerms : List VariadicTerm) (receiverTypes types : List Nat) (indices : List Int) :
    TypedResult :=
  match newSignature recv params results variadic lastTerms with
  | .error problem =>
    ⟨if problem == .missingParameter then "missing" else "invalid", indices, none, [], []⟩
  | .ok sig =>
    if !receiverTypes.isEmpty && recv.isNone then ⟨"receiver", indices, none, [], []⟩
    else
      let receiverBinding := BindAndList.bindTParams receiverTypes indices
      if receiverBinding.outcome == "rebind" || receiverBinding.outcome == "nil-parameter" then
        ⟨receiverBinding.outcome, receiverBinding.indices, none, [], []⟩
      else
        let binding := BindAndList.bindTParams types receiverBinding.indices
        if binding.outcome == "rebind" || binding.outcome == "nil-parameter" then
          ⟨binding.outcome, binding.indices, none, [], []⟩
        else
          let rparams := if receiverTypes.isEmpty then none else some receiverTypes.length
          let tparams := if types.isEmpty then none else some types.length
          ⟨"ok", binding.indices,
            some { sig with receiverTypeParameters := rparams, typeParameters := tparams },
            receiverTypes, types⟩

theorem newSignatureType_requiresReceiver :
    (newSignatureType none none none false [] [0] [] [-1]).outcome = "receiver" := rfl

theorem newSignatureType_partialBinding :
    (newSignatureType (some 1) none none false [] [0] [1, 0] [-1, -1]).indices = [0, 0] ∧
    (newSignatureType (some 1) none none false [] [0] [1, 0] [-1, -1]).outcome = "rebind" :=
  ⟨rfl, rfl⟩

theorem newSignatureType_preservesIndicesOnVariadicFailure (indices : List Int) :
    (newSignatureType (some 1) none none true [] [0] [1] indices).indices = indices := rfl

end GoLean.Go.Types.NewSignature
