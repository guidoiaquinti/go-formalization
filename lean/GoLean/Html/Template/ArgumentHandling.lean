namespace GoLean.Html.Template.ArgumentHandling

structure Arg where
  kind : Nat
  payload : Nat
  depth : Nat
  nilAt : Nat

private def dereference (stop : Arg → Bool) (a : Arg) : Nat → Arg
  | 0 => a
  | fuel+1 =>
    if a.depth == 0 || a.depth == a.nilAt || stop a then a
    else dereference stop { a with depth := a.depth-1 } fuel

def indirect (a : Arg) : Arg := dereference (fun _ => false) a a.depth

def indirectToStringerOrError (a : Arg) : Arg :=
  dereference (fun v => v.depth == 1 && (v.kind == 11 || v.kind == 12)) a a.depth

def indirectToJSONMarshaler (a : Arg) : Arg :=
  dereference (fun v => v.depth == 1 && v.kind == 13) a a.depth

def texts : Array String := #["", "x", " a ", "☀", "A\x00B", "null", "123", "x\ny"]

private def stringKind (a : Arg) : Bool := a.depth == 0 && 1 ≤ a.kind && a.kind ≤ 8

private def format (a : Arg) : String :=
  if a.kind == 0 || (a.depth != 0 && a.depth == a.nilAt) then "<nil>"
  else if stringKind a then texts[a.payload % texts.size]!
  else if a.kind == 10 then if a.payload % 2 == 0 then "false" else "true"
  else if a.kind == 11 && a.depth == 1 then "S" ++ toString a.payload
  else if a.kind == 12 then "E" ++ toString a.payload
  else toString a.payload

private def sprint (args : List Arg) : String :=
  (args.foldl (fun (output, prev) a =>
    let between := match prev with
      | none => ""
      | some b => if stringKind a || stringKind b then "" else " "
    (output ++ between ++ format a, some a)) ("", none)).1

def evalArgs (args : List Arg) : String × List Arg :=
  let normalized := args.map indirectToStringerOrError
  (sprint normalized, normalized)

def stringify (args : List Arg) : String × Nat × List Arg :=
  let formatted :=
    let active := (args.filter (fun a => a.kind != 0)).map indirectToStringerOrError
    (sprint active, 0, active ++ args.drop active.length)
  match args with
  | [only] =>
    let direct := indirect only
    if stringKind direct then (format direct, direct.kind-1, args) else formatted
  | _ => formatted

def commentEscaper (_args : List Arg) : String := ""

theorem indirect_nonpointer (kind data : Nat) : indirect ⟨kind,data,0,0⟩ = ⟨kind,data,0,0⟩ := rfl

theorem indirectToStringerOrError_nonpointer (kind data : Nat) :
    indirectToStringerOrError ⟨kind,data,0,0⟩ = ⟨kind,data,0,0⟩ := rfl

theorem indirectToJSONMarshaler_nonpointer (kind data : Nat) :
    indirectToJSONMarshaler ⟨kind,data,0,0⟩ = ⟨kind,data,0,0⟩ := rfl

theorem evalArgs_empty : evalArgs [] = ("",[]) := rfl

theorem stringify_empty : stringify [] = ("",0,[]) := rfl

theorem commentEscaper_empty (args : List Arg) : commentEscaper args = "" := rfl

end GoLean.Html.Template.ArgumentHandling
