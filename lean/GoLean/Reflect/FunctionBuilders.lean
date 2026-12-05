namespace GoLean.Reflect.FunctionBuilders

structure Signature where
  inputs : Nat
  outputs : Nat
  variadic : Bool

/-- Go 1.27.0 src/reflect/type.go:1915–1927 and 1953–1956. Validate
the variadic tail before the total parameter limit. -/
def funcOf (inputCount outputCount : Nat) (variadic isSliceTail : Bool) : Except Nat Signature :=
  if variadic && (inputCount = 0 || !isSliceTail) then .error 1
  else if inputCount+outputCount > 128 then .error 2
  else .ok ⟨inputCount, outputCount, variadic⟩

structure Returned where
  typ : Nat
  value : Int

/-- Go 1.27.0 src/reflect/makefunc.go:47–73 and value.go:697–815.
Invoke the supplied callback with the supplied logical argument frame.
On the represented signatures, result types must be identical. -/
def makeFunc (isFunc : Bool) (outputs : List Nat) (args : List Int)
    (fn : List Int → Except Nat (List Returned)) : Except Nat (List Int) :=
  if !isFunc then .error 3
  else do
    let returned ← fn args
    if returned.length != outputs.length then throw 4
    if returned.map Returned.typ != outputs then throw 5
    return returned.map Returned.value

theorem funcOf_missingTail (outputs : Nat) (sliceTail : Bool) :
    funcOf 0 outputs true sliceTail = .error 1 := rfl

theorem makeFunc_wrongKind (outputs : List Nat) (args : List Int)
    (fn : List Int → Except Nat (List Returned)) :
    makeFunc false outputs args fn = .error 3 := rfl

end GoLean.Reflect.FunctionBuilders
