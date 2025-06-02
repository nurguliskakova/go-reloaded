package utils

func Process(str string) string {
	for {
		prev := str
		str = AllGrammar(str)
		str = Case(str)
		str = CmdDecim(str)

		if str == prev {
			break
		}
	}
	return str
}
