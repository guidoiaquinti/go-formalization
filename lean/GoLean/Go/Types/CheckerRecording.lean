namespace GoLean.Go.Types.CheckerRecording

/-- Classify the map entry written for an ordinary declaration or identifier use. -/
def recordObject (enabled : Bool) (obj : Nat) : String :=
  if !enabled then "disabled" else
  match obj with
  | 0 => "X"
  | 1 => "Y"
  | _ => "nil-entry"

def checkerRecordDef := recordObject

def checkerRecordUse := recordObject

/-- Invalid operands leave prior entries intact. Other operands replace an enabled entry. -/
def checkerRecordTypeAndValue (enabled prior : Bool) (variant : Nat) : String :=
  if !enabled then "disabled" else
  match variant with
  | 0 => if prior then "prior" else "absent"
  | 1 => "int"
  | 2 => "string"
  | 3 => "untyped int:17"
  | _ => "untyped bool:true"

/-- Record identifier uses while preserving a top-level assignment target's used flag. -/
def checkerUse1 (lhs prior : Bool) (form : Nat) : String :=
  let identifier := form == 2 || form == 3
  let compound := form == 6 || form == 7
  let uses := if form == 6 then 2 else if identifier || form == 5 || form == 7 then 1 else 0
  let used := prior || compound || (!lhs && identifier)
  let diagnostic := if form == 4 then "@2" else ""
  s!"{form != 4}:{uses}:{used}{diagnostic}"

end GoLean.Go.Types.CheckerRecording
