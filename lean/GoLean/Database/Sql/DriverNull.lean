namespace GoLean.Database.Sql.Driver

inductive Conversion where
  | nullValue
  | rejected
  | delegated (value : Int) (failed : Bool)
  | panicked

def convertNull (isNil : Bool) (delegate : Unit → Conversion) : Conversion :=
  if isNil then .nullValue else delegate ()

def convertNotNull (isNil : Bool) (delegate : Unit → Conversion) : Conversion :=
  if isNil then .rejected else delegate ()

theorem convertNull_nil (delegate : Unit → Conversion) :
    convertNull true delegate = .nullValue := rfl

theorem convertNotNull_nil (delegate : Unit → Conversion) :
    convertNotNull true delegate = .rejected := rfl

end GoLean.Database.Sql.Driver
