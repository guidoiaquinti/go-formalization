package iter

type GoLeanCoro = coro

func GoLeanNewcoro(f func(*GoLeanCoro)) *GoLeanCoro { return newcoro(f) }
func GoLeanCoroswitch(c *GoLeanCoro)                { coroswitch(c) }
