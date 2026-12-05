namespace GoLean.Text.Template.Parse

/-- Return the stored signed NodeType value. -/
def nodeTypeType (nodeType : Int) : Int := nodeType

theorem nodeTypeType_spec (nodeType : Int) : nodeTypeType nodeType = nodeType := rfl

/-- Return the stored signed source position. -/
def posPosition (position : Int) : Int := position

theorem posPosition_spec (position : Int) : posPosition position = position := rfl

end GoLean.Text.Template.Parse
