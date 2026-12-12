package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/i18n"
)

type response struct {
	Schema   int    `json:"schema_version"`
	Status   string `json:"status"`
	Code     string `json:"code,omitempty"`
	Version  string `json:"version,omitempty"`
	Language string `json:"language,omitempty"`
	Level    string `json:"log_level,omitempty"`
}

func (in invocation) writeResult(out io.Writer) error {
	result := response{Schema: 1, Status: "ok"}
	var text string
	switch in.action {
	case "network.ip", "network.interfaces":
		return in.writeNetwork(out)
	case "version":
		result.Version = version
		text = "chalchi " + version
	case "validate":
		result.Language, result.Level = in.lang, in.level
		text = fmt.Sprintf(i18n.Message(in.lang, "valid"), in.lang, in.level)
	default:
		text = i18n.Message(in.lang, "help")
		if in.networkHelp {
			text = i18n.Message(in.lang, "network_help")
		}
	}
	var err error
	if in.json && in.action != "help" {
		err = json.NewEncoder(out).Encode(result)
	} else {
		_, err = fmt.Fprintln(out, text)
	}
	if err != nil {
		return errOutput
	}
	return nil
}

func (in invocation) writeError(out, diagnostics io.Writer, err error) int {
	status, code := failure(err)
	if in.json && !errors.Is(err, errOutput) {
		if json.NewEncoder(out).Encode(response{Schema: 1, Status: "error", Code: code}) != nil {
			status, code = failure(errOutput)
		}
	}
	fmt.Fprintln(diagnostics, i18n.Message(in.lang, code))
	return status
}
