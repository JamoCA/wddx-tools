package main

// extractBoolFlag removes every occurrence of --name or -name from args and
// reports whether any was present. Use for boolean flags that must work
// before or after positional arguments.
func extractBoolFlag(args []string, name string) (rest []string, present bool) {
	for _, a := range args {
		if a == "--"+name || a == "-"+name {
			present = true
			continue
		}
		rest = append(rest, a)
	}
	return rest, present
}
