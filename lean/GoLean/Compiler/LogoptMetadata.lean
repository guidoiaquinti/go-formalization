namespace GoLean.Compiler.LogoptMetadata

structure LogPosition where
  filename : Nat
  line : Nat
  column : Nat
  deriving DecidableEq

def normalizedPosition (filename line column : Nat) : LogPosition :=
  if line ≥ 1048574 then ⟨filename,1048574,0⟩
  else ⟨filename,line,min column 255⟩

structure LogDiagnostic where
  first : LogPosition
  last : LogPosition
  what : List Nat
  pass : List Nat
  functionName : List Nat
  targets : List Nat
  deriving DecidableEq

def newLoggedOpt (first last : LogPosition) (what pass functionName targets : List Nat) : LogDiagnostic :=
  ⟨first,last,what,pass.map (fun b => if b == 32 then 95 else b),functionName,targets⟩

def enabled : Nat → Option Bool
  | 0 => some false
  | 1 => some true
  | _ => none

def byPosLen (entries : List LogDiagnostic) : Nat := entries.length

def byPosLess (a b : LogPosition) : Bool :=
  a.filename < b.filename ||
    (a.filename == b.filename &&
      (a.line < b.line || (a.line == b.line && a.column < b.column)))

def byPosSwap (entries : List Nat) (left right : Nat) : List Nat :=
  match entries[left]?, entries[right]? with
  | some a, some b => (entries.set left b).set right a
  | _,_ => entries

def newRange (p q : LogPosition) : (Nat × Nat) × (Nat × Nat) :=
  ((p.line,p.column),(q.line,q.column))

theorem newLoggedOpt_spaces (p q : LogPosition) :
    (newLoggedOpt p q [32] [32,9,32] [32] [7]).pass = [95,9,95] := rfl
theorem enabled_unknown : enabled 2 = none := rfl
theorem byPosLen_empty : byPosLen [] = 0 := rfl
theorem byPosLess_tie (p : LogPosition) : byPosLess p p = false := by
  simp [byPosLess]
theorem byPosSwap_pair : byPosSwap [4,7] 0 1 = [7,4] := rfl
theorem newRange_exact (p q : LogPosition) :
    newRange p q = ((p.line,p.column),(q.line,q.column)) := rfl

end GoLean.Compiler.LogoptMetadata
