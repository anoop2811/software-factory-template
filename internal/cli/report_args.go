package cli

// reportArgs accepts each required named input once and an optional --json.
// The map is local to one invocation. Never reflect invalid input in errors.
func reportArgs(args []string, fields map[string]*string) (machine, ok bool) {
	for len(args) > 0 {
		if args[0] == "--json" && !machine {
			machine = true
			args = args[1:]
			continue
		}
		dest, ok := fields[args[0]]
		if !ok || len(args) < 2 {
			return false, false
		}
		*dest = args[1]
		delete(fields, args[0])
		args = args[2:]
	}
	return machine, len(fields) == 0
}
