namespace GoLean.IO

structure LimitedReaderState (α : Type) where
  reader : α
  remaining : Int

/-- Go 1.27.0 io/io.go:461. The returned state retains the exact reader
interface, including a nil interface or a typed nil. -/
def limitReader (reader : α) (remaining : Int) : LimitedReaderState α :=
  ⟨reader, remaining⟩

theorem limitReader_reader (reader : α) (remaining : Int) :
    (limitReader reader remaining).reader = reader := rfl

theorem limitReader_remaining (reader : α) (remaining : Int) :
    (limitReader reader remaining).remaining = remaining := rfl

end GoLean.IO
