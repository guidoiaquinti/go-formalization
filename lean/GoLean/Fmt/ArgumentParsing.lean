namespace GoLean.Fmt

/-- Go 1.27.0 fmt/print.go:344–347. -/
def tooLarge (x : Int) : Bool := x > 1000000 || x < -1000000

private def decimalLoop (endIndex index num : Nat) (found : Bool) :
    List Nat → Nat × Bool × Nat
  | [] => (num,found,index)
  | byte::rest =>
    if byte ≥ 48 && byte ≤ 57 then
      if tooLarge num then (0,false,endIndex)
      else decimalLoop endIndex (index+1) (num*10+byte-48) true rest
    else (num,found,index)

/-- Go 1.27.0 fmt/print.go:350–362. Bounds are valid byte offsets. -/
def parseNum (bytes : List Nat) (start stop : Nat) : Nat × Bool × Nat :=
  if start ≥ stop then (0,false,stop)
  else decimalLoop stop start 0 false ((bytes.drop start).take (stop-start))

/-- Go 1.27.0 fmt/print.go:960–977. The caller normally supplies '['. -/
def parseArgNumber (bytes : List Nat) : Int × Nat × Bool :=
  if bytes.length < 3 then (0,1,false) else
    match (bytes.drop 1).findIdx? (fun x => x == 93) with
    | none => (0,1,false)
    | some after =>
      let endIndex := after+1
      let (width,ok,next) := parseNum bytes 1 endIndex
      if !ok || next != endIndex then (0,endIndex+1,false)
      else (Int.ofNat width-1,endIndex+1,true)

/-- Go 1.27.0 fmt/print.go:982–994. The last two flags are reordered
and goodArgNum after the call. -/
def argNumber (bytes : List Nat) (arg i count : Nat) (reordered good : Bool) :
    Nat × Nat × Bool × Bool × Bool :=
  if bytes[i]? != some 91 then (arg,i,false,reordered,good)
  else
    let (index,width,ok) := parseArgNumber (bytes.drop i)
    if ok && index ≥ 0 && index < count then (index.toNat,i+width,true,true,good)
    else (arg,i+width,ok,true,false)

inductive IntegerArgument where
  | signed (n : Int)
  | unsigned (n : Nat)
  | other

/-- Go 1.27.0 fmt/print.go:922–954, for 64-bit Go int. -/
def intFromArg (args : List IntegerArgument) (index : Nat) : Int × Bool × Nat :=
  match args[index]? with
  | none => (0,false,index)
  | some arg =>
    let value : Option Int := match arg with
      | .signed n => some n
      | .unsigned n => if n < 2^63 then some (Int.ofNat n) else none
      | .other => none
    match value with
    | some n => if tooLarge n then (0,false,index+1) else (n,true,index+1)
    | none => (0,false,index+1)

theorem tooLarge_boundary : tooLarge 1000000 = false := rfl
theorem parseNum_empty (bytes : List Nat) (i : Nat) : parseNum bytes i i = (0,false,i) := by
  simp [parseNum]
theorem parseArgNumber_zero : parseArgNumber [91,48,93] = (-1,3,true) := rfl
theorem argNumber_absent : argNumber [] 2 0 3 false true = (2,0,false,false,true) := rfl
theorem intFromArg_missing (i : Nat) : intFromArg [] i = (0,false,i) := rfl

end GoLean.Fmt
