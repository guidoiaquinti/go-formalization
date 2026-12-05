import GoLean.Reflect.TypeFieldByName

namespace GoLean.Reflect.StructFieldByName

open GoLean.Reflect.VisibleFields (Field Candidate)
open GoLean.Reflect.TypeFieldByName
  (fieldByName declaredMatches declaredChildren MissPath Terminal)

/-- Go 1.27.0, src/reflect/type.go:1345–1364. A genuine struct receiver
takes the struct branch of the public field-name model. -/
def structFieldByName (nodes : Array (List Field)) (query : Nat) :
    Except String (Option Candidate) :=
  fieldByName nodes none query

theorem structFieldByName_empty (nodes : Array (List Field)) :
    structFieldByName nodes 0 = .ok none :=
  GoLean.Reflect.TypeFieldByName.empty_name nodes

theorem structFieldByName_direct (nodes : Array (List Field)) (query : Nat) (found : Candidate)
    (nonempty : query ≠ 0) (first : (declaredMatches nodes query ⟨0, [], []⟩).head? = some found) :
    structFieldByName nodes query = .ok (some found) :=
  GoLean.Reflect.TypeFieldByName.direct_first nodes query found nonempty first

theorem structFieldByName_first_terminating_frontier
    (nodes : Array (List Field)) (query distance extra : Nat)
    (terminal : List GoLean.Reflect.TypeFieldByName.Visit) (result : Option Candidate)
    (nonempty : query ≠ 0) (size : nodes.size = distance + (extra + 1))
    (rootMiss : (declaredMatches nodes query ⟨0, [], []⟩).head? = none)
    (misses : MissPath nodes query distance (declaredChildren nodes ⟨0, [], []⟩) terminal)
    (stop : Terminal nodes query terminal result) :
    structFieldByName nodes query = .ok result :=
  GoLean.Reflect.TypeFieldByName.first_terminating_frontier nodes query distance extra
    terminal result nonempty size rootMiss misses stop

end GoLean.Reflect.StructFieldByName
