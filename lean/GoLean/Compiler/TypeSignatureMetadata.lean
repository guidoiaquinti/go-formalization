namespace GoLean.Compiler.TypeSignatureMetadata

/-- Pinned Go 1.27.0 cmd/compile/internal/types/type.go:320–324, 832–875.
    A signature stores its fields in a single allocation, with two partition
    points. Field identities are opaque and storage aliasing is observed in Go. -/
structure Signature where
  allFields : List Nat
  startParams : Nat
  startResults : Nat
  lastParamVariadic : Bool

structure FieldSlice where
  entries : List Nat
  capacity : Nat

private def slice (f : Signature) (start stop : Nat) : FieldSlice :=
  ⟨(f.allFields.drop start).take (stop-start),f.allFields.length-start⟩

def recvs (f : Signature) : FieldSlice := slice f 0 f.startParams
def params (f : Signature) : FieldSlice := slice f f.startParams f.startResults
def results (f : Signature) : FieldSlice := slice f f.startResults f.allFields.length
def recvParamsResults (f : Signature) : FieldSlice := ⟨f.allFields,f.allFields.length⟩
def recvParams (f : Signature) : FieldSlice := slice f 0 f.startResults
def paramsResults (f : Signature) : FieldSlice := slice f f.startParams f.allFields.length

def numRecvs (f : Signature) : Nat := (recvs f).entries.length
def numParams (f : Signature) : Nat := (params f).entries.length
def numResults (f : Signature) : Nat := (results f).entries.length

def variadic (f : Signature) : Bool := numParams f > 0 && f.lastParamVariadic
def recv (f : Signature) : Option Nat :=
  match (recvs f).entries with | [id] => some id | _ => none
def param (f : Signature) (i : Nat) : Option Nat := (params f).entries[i]?
def result (f : Signature) (i : Nat) : Option Nat := (results f).entries[i]?

private def exampleSig : Signature := ⟨[4,7,9,11],1,3,true⟩

theorem recvs_prefix : (recvs exampleSig).entries = [4] ∧ (recvs exampleSig).capacity = 4 := ⟨rfl,rfl⟩
theorem params_middle : (params exampleSig).entries = [7,9] ∧ (params exampleSig).capacity = 3 := ⟨rfl,rfl⟩
theorem results_suffix : (results exampleSig).entries = [11] := rfl
theorem recvParamsResults_all (f : Signature) : (recvParamsResults f).entries = f.allFields := rfl
theorem recvParams_prefix : (recvParams exampleSig).entries = [4,7,9] := rfl
theorem paramsResults_suffix : (paramsResults exampleSig).entries = [7,9,11] := rfl
theorem numRecvs_one : numRecvs exampleSig = 1 := rfl
theorem numParams_two : numParams exampleSig = 2 := rfl
theorem numResults_one : numResults exampleSig = 1 := rfl
theorem variadic_empty : variadic ⟨[4,9],1,1,true⟩ = false := rfl
theorem recv_first : recv exampleSig = some 4 := rfl
theorem param_second : param exampleSig 1 = some 9 := rfl
theorem result_first : result exampleSig 0 = some 11 := rfl

end GoLean.Compiler.TypeSignatureMetadata
