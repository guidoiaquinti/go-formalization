namespace GoLean.Go.Types

abbrev TypeListView := Option (Option (List Nat))

def typeListList (l : TypeListView) : Option (List Nat) := l.join
def typeParamListList (l : TypeListView) : Option (List Nat) := l.join

def typeListLen (l : TypeListView) : Nat := (typeListList l).getD [] |>.length
def typeParamListLen (l : TypeListView) : Nat := (typeParamListList l).getD [] |>.length

def typeListAt (l : TypeListView) (i : Int) : Option Nat :=
  if i < 0 then none else ((typeListList l).getD [])[i.toNat]?

def typeParamListAt (l : TypeListView) (i : Int) : Option Nat :=
  if i < 0 then none else ((typeParamListList l).getD [])[i.toNat]?

private def runYields (values : List Nat) (stop : Nat) : List Nat :=
  values.take (stop + 1)

def typeListTypes (l : TypeListView) (stop : Nat) : List Nat :=
  runYields ((typeListList l).getD []) stop

def typeParamListTypeParams (l : TypeListView) (stop : Nat) : List Nat :=
  runYields ((typeParamListList l).getD []) stop

def newTypeList (xs : List Nat) : TypeListView :=
  if xs.isEmpty then none else some (some xs)

theorem typeListList_nil : typeListList none = none := rfl
theorem typeParamListList_nil : typeParamListList none = none := rfl
theorem typeListLen_nil : typeListLen none = 0 := rfl
theorem typeParamListLen_nil : typeParamListLen none = 0 := rfl
theorem typeListAt_negative (l : TypeListView) : typeListAt l (-1) = none := rfl
theorem typeParamListAt_negative (l : TypeListView) : typeParamListAt l (-1) = none := rfl
theorem typeListTypes_stops : typeListTypes (some (some [1, 2])) 0 = [1] := rfl
theorem typeParamListTypeParams_stops : typeParamListTypeParams (some (some [1, 2])) 0 = [1] := rfl
theorem newTypeList_empty : newTypeList [] = none := rfl

end GoLean.Go.Types
