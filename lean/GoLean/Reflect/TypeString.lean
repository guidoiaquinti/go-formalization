namespace GoLean.Reflect.TypeString

/-- Go 1.27.0, src/reflect/type.go:601–608. The field stores the
resolved name bytes. ExtraStar indicates a leading stored '*' byte. -/
def typeString (extraStar : Bool) (name : List UInt8) : List UInt8 :=
  if extraStar then name.drop 1 else name

theorem typeString_unmarked (name : List UInt8) :
    typeString false name = name := rfl

theorem typeString_marked (head : UInt8) (name : List UInt8) :
    typeString true (head :: name) = name := rfl

end GoLean.Reflect.TypeString
