// Package i18n provides fixed human-readable CLI text.
package i18n

func Message(language, key string) string {
	if language == "es" {
		return spanish[key]
	}
	return english[key]
}
