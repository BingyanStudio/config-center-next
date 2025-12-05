package utils

func IsValidConfigType(t string) bool {
	switch t {
	case "str", "json", "yaml", "toml":
		return true
	default:
		return false
	}
}
