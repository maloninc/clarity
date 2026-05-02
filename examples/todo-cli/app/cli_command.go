package app

// IsSupported checks whether the CLI command is supported by the todo application.
func IsSupported(command string) bool {
	switch command {
	case "help", "add", "list", "complete":
		return true
	default:
		return false
	}
}

// RequiresArgument checks whether the CLI command requires an additional positional argument.
func RequiresArgument(command string) bool {
	switch command {
	case "add", "complete":
		return true
	default:
		return false
	}
}
