namespace GoLean.Go.Types.CheckerEntry

/-- Look up a constant using the universe, package, or supplied local expression position. -/
def checkExpr (scope kind : Nat) (n : Int) : String :=
  if scope == 3 then "position"
  else match kind with
  | 0 => if scope == 0 then "undefined@2"
         else s!"untyped int:{if scope == 2 then n + 1 else n}"
  | 1 => "untyped int:3"
  | 2 => "untyped bool:true"
  | _ => "undefined@2"

/-- Model an incremental file batch and a successful follow-up reading the original constant. -/
def checkerFiles (mode : Nat) (n : Int) : String :=
  let recovery := n + 2
  match mode with
  | 0 => s!"ok:{n+1}:{recovery}"
  | 1 => s!"undefined@23:{n+1}:{recovery}"
  | 2 => s!"package@0:-:{recovery}"
  | _ => s!"ok:-:{recovery}"

end GoLean.Go.Types.CheckerEntry
