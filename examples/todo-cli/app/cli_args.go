package app

// HasAtLeast checks whether the CLI argument list contains at least the requested number of entries.
func HasAtLeast(args []string, count int) bool {
	return len(args) >= count
}

// DefaultPath returns the default todo file path used by the CLI application.
func DefaultPath() string {
	return "todos.json"
}

// Command extracts the command name from the CLI argument list.
func Command(args []string) string {
	if !HasAtLeast(args, 2) {
		return ""
	}

	return args[1]
}

// OptionalArg returns an optional CLI argument or an empty string when it is missing.
func OptionalArg(args []string, index int) string {
	if index >= 0 && index < len(args) {
		return args[index]
	}

	return ""
}
