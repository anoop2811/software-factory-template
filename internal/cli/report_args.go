package cli

// reportArgs accepts each required named input once and each optional
// switch at most once. Both maps are local to the invocation.
func reportArgs(args []string, fields map[string]*string, switches map[string]*bool) bool {
	for len(args) > 0 {
		if dest, ok := switches[args[0]]; ok {
			*dest = true
			delete(switches, args[0])
			args = args[1:]
			continue
		}
		dest, ok := fields[args[0]]
		if !ok || len(args) < 2 {
			return false
		}
		*dest = args[1]
		delete(fields, args[0])
		args = args[2:]
	}
	return len(fields) == 0
}
