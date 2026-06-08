package models

func hashValueToBool(s string) bool {
	return s != "0"
}

func boolToHashValue(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
