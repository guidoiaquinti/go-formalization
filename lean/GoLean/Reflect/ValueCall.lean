namespace GoLean.Reflect

structure CallArg where
  shape : Nat
  value : Int := 0
  elements : List Int := []
  nil : Bool := false
  hidden : Bool := false

structure CallResult where
  status : String
  trace : String := "-"
  first : Option Int := none

private def bad (status : String) : CallResult := ⟨"!" ++ status,"-",none⟩

private def accepts (argument : CallArg) (shape : Nat) : Bool :=
  argument.shape == shape || shape == 3 && argument.shape == 4

private def showInts (xs : List Int) : String := String.intercalate "." (xs.map toString)

private def performCall (fn : Nat) (hidden panicCallback slice : Bool) (args : List CallArg) :
    CallResult := Id.run do
  if fn == 0 then return bad "kind0"
  if fn == 1 then return bad "kind1"
  if hidden then return bad "readonly"
  if fn == 2 then return bad "nil"
  let variadic := fn == 4 || fn == 5
  if slice && !variadic then return bad "nonvariadic"
  let fixed := if variadic then 1 else if fn == 6 then 0 else 2
  let count := if slice then fixed+1 else fixed
  if args.length < count then return bad "few"
  if (slice || !variadic) && args.length > count then return bad "many"
  if args.any (fun a => a.shape == 0) then return bad "zero"
  let expected := if slice then [1,3] else if variadic then [1] else if fn == 6 then [] else [1,2]
  let initial := args.take count
  if ((initial.zip expected).any (fun (a,k) => !accepts a k)) then return bad "type"
  let extra := if variadic && !slice then args.drop fixed else []
  for a in extra do
    if !accepts a 1 then return bad "tail-type"
    if a.hidden then return bad "readonly-tail"
  if initial.any (·.hidden) then return bad "readonly"
  if fn == 6 then
    return ⟨if panicCallback then "!callback" else "empty","zero",none⟩
  let a := (args.head?.map (·.value)).getD 0
  let b := args[1]?.getD ⟨0,0,[],false,false⟩
  if !variadic then
    return ⟨if panicCallback then "!callback" else s!"{a*2+b.value}:fixed{a-b.value}",
      s!"fixed:{a}:{b.value}",none⟩
  let xs := if slice then b.elements else extra.map (·.value)
  let isNil := slice && b.nil
  let sum := xs.foldl (· + ·) (a + (if fn == 5 then 33 else 0))
  return ⟨if panicCallback then "!callback" else s!"{sum}:{xs.length}:{isNil}",
    s!"var:{a}:{isNil}:{showInts xs}",if slice && !xs.isEmpty then some (if xs.head? == some (-77) then -78 else -77) else none⟩

/-- Go 1.27.0, reflect/value.go:366–552. The callback's function
body is a fixture contract, independent of reflection's ABI transport. -/
def valueCall (fn : Nat) (hidden panicCallback : Bool) (args : List CallArg) : CallResult :=
  performCall fn hidden panicCallback false args

/-- Go 1.27.0, reflect/value.go:380–552. This profile leaves the final
variadic slice intact and checks its element alias after the call. -/
def valueCallSlice (fn : Nat) (hidden panicCallback : Bool) (args : List CallArg) : CallResult :=
  performCall fn hidden panicCallback true args

theorem valueCall_invalid (hidden panicCallback : Bool) (args : List CallArg) :
    (valueCall 0 hidden panicCallback args).status = "!kind0" := rfl
theorem valueCallSlice_fixed (panicCallback : Bool) (args : List CallArg) :
    (valueCallSlice 3 false panicCallback args).status = "!nonvariadic" := rfl

end GoLean.Reflect
