namespace GoLean.Database.Sql.Driver

def rowsAffected (rows : BitVec 64) : BitVec 64 × Option String := (rows, none)

def rowsLastInsertId (_ : BitVec 64) : BitVec 64 × Option String :=
  (0, some "LastInsertId is not supported by this driver")

def noRowsLastInsertId : BitVec 64 × Option String :=
  (0, some "no LastInsertId available after DDL statement")

def noRowsAffected : BitVec 64 × Option String :=
  (0, some "no RowsAffected available after DDL statement")

theorem rowsAffected_value (rows : BitVec 64) : rowsAffected rows = (rows, none) := rfl
theorem rowsLastInsertId_constant (rows : BitVec 64) :
    rowsLastInsertId rows = rowsLastInsertId 0 := rfl
theorem noRowsLastInsertId_error :
    noRowsLastInsertId = (0, some "no LastInsertId available after DDL statement") := rfl
theorem noRowsAffected_error :
    noRowsAffected = (0, some "no RowsAffected available after DDL statement") := rfl

end GoLean.Database.Sql.Driver
