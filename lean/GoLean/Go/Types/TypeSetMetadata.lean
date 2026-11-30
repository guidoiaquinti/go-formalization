import GoLean.Go.Types.TermList

namespace GoLean.Go.Types.TypeSetMetadata

open TermList (Terms termListString)

structure TypeSet where
  terms : Terms
  methods : List String
  comparable : Bool

def typeSetString (s : TypeSet) : String :=
  if TermList.isEmpty s.terms then "∅"
  else if TermList.isAll s.terms && !s.comparable && s.methods.isEmpty then "𝓤"
  else
    let comparableText := if s.comparable then ["comparable"] else []
    let termText := if TermList.isAll s.terms then [] else [termListString s.terms]
    "{" ++ String.intercalate "; " (comparableText ++ s.methods ++ termText) ++ "}"

def subsetOf (left right : TypeSet) : Bool :=
  TermList.subsetOf left.terms right.terms

/-- The callback projects the comparableType call, including mutation of
    a caller's seen map. None in the answer records a nil-term panic. -/
private def compareTerms {State : Type}
    (compare : TermList.Entry → State → Bool × State) : Terms → State → Option Bool × State
  | [], state => (some true, state)
  | term :: rest, state =>
    if term.term.isNone then (none, state)
    else
      let (accepted, next) := compare term state
      if accepted then compareTerms compare rest next else (some false, next)

def isComparable {State : Type}
    (s : TypeSet) (compare : TermList.Entry → State → Bool × State)
    (state : State) : Option Bool × State :=
  if TermList.isAll s.terms then (some s.comparable, state)
  else if TermList.isEmpty s.terms then (some false, state)
  else compareTerms compare s.terms state

theorem typeSetString_empty (methods : List String) (comparable : Bool) :
    typeSetString ⟨[], methods, comparable⟩ = "∅" := rfl

theorem subsetOf_methods (x y : Terms) (a b : List String) (c d : Bool) :
    subsetOf ⟨x, a, c⟩ ⟨y, b, d⟩ = TermList.subsetOf x y := rfl

theorem isComparable_empty {State : Type} (methods : List String) (comparable : Bool)
    (check : TermList.Entry → State → Bool × State) (state : State) :
    isComparable ⟨[], methods, comparable⟩ check state = (some false, state) := rfl

end GoLean.Go.Types.TypeSetMetadata
