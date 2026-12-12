package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/i18n"
	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/network"
)

type networkResponse struct {
	Schema  int               `json:"schema_version"`
	Status  string            `json:"status"`
	Command string            `json:"command"`
	Code    network.Code      `json:"code,omitempty"`
	Local   *network.Local    `json:"local,omitempty"`
	Public  *network.Public   `json:"public,omitempty"`
	Errors  []network.Failure `json:"errors,omitempty"`
}

func (in invocation) writeNetwork(out io.Writer) error {
	r := in.report
	if in.json {
		v := networkResponse{Schema: 1, Status: "ok", Command: in.action, Local: r.Local, Public: r.Public, Errors: r.Errors}
		if len(r.Errors) > 0 {
			v.Status = "partial"
			if r.Local == nil && r.Public == nil {
				v.Status = "error"
				v.Code = network.NetworkFailed
				if len(r.Errors) == 1 {
					v.Code = r.Errors[0].Code
					v.Errors = nil
				}
			}
		}
		if err := json.NewEncoder(out).Encode(v); err != nil {
			return errOutput
		}
		return nil
	}
	var b strings.Builder
	msg := func(k string) string { return i18n.Message(in.lang, k) }
	if r.Local != nil {
		in.writeLocal(&b, r.Local)
	}
	if r.Public != nil {
		fmt.Fprintf(&b, "%s (%s)  %s\n", msg("public_title"), familyLabel(r.Public.Family), r.Public.Address)
	}
	if b.Len() > 0 {
		if _, err := io.WriteString(out, b.String()); err != nil {
			return errOutput
		}
	}
	return nil
}

func safeName(name string) string {
	q := strconv.Quote(name)
	return q[1 : len(q)-1]
}

func familyLabel(s string) string {
	if s == "ipv4" {
		return "IPv4"
	}
	return "IPv6"
}

func (in invocation) networkDiagnostics(w io.Writer) {
	for _, e := range in.report.Errors {
		fmt.Fprintln(w, i18n.Message(in.lang, string(e.Code)))
	}
}

func (in invocation) writeLocal(b *strings.Builder, local *network.Local) {
	msg := func(k string) string { return i18n.Message(in.lang, k) }
	title := "local_title"
	if in.options.Inventory {
		title = "interfaces_title"
	}
	fmt.Fprintln(b, msg(title))
	if len(local.Interfaces) == 0 {
		fmt.Fprintln(b, msg("empty_interfaces"))
	}
	for _, i := range local.Interfaces {
		state := msg("down")
		if i.Up {
			state = msg("up")
		}
		running := msg("not_running")
		if i.Running {
			running = msg("running")
		}
		fmt.Fprintf(b, "%s (#%d) — %s, %s", safeName(i.Name), i.Index, state, running)
		if i.Loopback {
			fmt.Fprintf(b, ", %s", msg("loopback"))
		}
		if i.PointToPoint {
			fmt.Fprintf(b, ", %s", msg("point_to_point"))
		}
		fmt.Fprintln(b)
		for _, a := range i.Addresses {
			addr := a.Address
			if a.Zone != "" {
				addr += "%" + safeName(a.Zone)
			}
			fmt.Fprintf(b, "  %s  %s/%d  %s\n", familyLabel(a.Family), addr, a.PrefixLength, msg(a.Scope))
		}
		if i.AddressError != "" {
			fmt.Fprintln(b, " ", msg("addresses_unavailable"))
		}
	}
	fmt.Fprintln(b, msg("routes_title"))
	for _, family := range []struct {
		label string
		route network.Route
	}{{"IPv4", local.Routes.IPv4}, {"IPv6", local.Routes.IPv6}} {
		fmt.Fprintf(b, "  %s  %s", family.label, msg(family.route.Status))
		for _, name := range family.route.Interfaces {
			fmt.Fprintf(b, "  %s", safeName(name))
		}
		if len(family.route.Scoped) > 0 {
			fmt.Fprintf(b, "  (%s", msg("scoped"))
			for _, name := range family.route.Scoped {
				fmt.Fprintf(b, "  %s", safeName(name))
			}
			fmt.Fprint(b, ")")
		}
		fmt.Fprintln(b)
	}
}
