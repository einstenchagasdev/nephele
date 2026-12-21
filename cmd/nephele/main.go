// Command nephele is the single-entrypoint CLI control plane for Nephele.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/einstenchagasdev/nephele/internal/core/diag"
	"github.com/einstenchagasdev/nephele/internal/core/secmodel"
)

var (
	version = "0.0.0"
	commit  = "dev"
)

type commandSpec struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

var registeredCommands = []commandSpec{
	{Name: "help", Description: "Show available commands (supports --json)"},
	{Name: "version", Description: "Print Nephele 3-part SemVer version (supports --json)"},
	{Name: "verify-target", Description: "Validate target Android user ID (>0) and package name via pure Layer-0 secmodel"},
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		writeErr(os.Stderr, err)
		os.Exit(diag.ExitCode(err))
	}
}

func run(args []string, stdout, _ io.Writer) error {
	if len(args) == 0 {
		return cmdHelp(false, stdout)
	}

	switch args[0] {
	case "help", "-h", "--help":
		jsonOut, err := parseJSONOnlyFlag(args[1:])
		if err != nil {
			return err
		}
		return cmdHelp(jsonOut, stdout)
	case "version", "--version":
		jsonOut, err := parseJSONOnlyFlag(args[1:])
		if err != nil {
			return err
		}
		return cmdVersion(jsonOut, stdout)
	case "verify-target":
		return cmdVerifyTarget(args[1:], stdout)
	default:
		return diag.Contract("err_unknown_command", fmt.Sprintf("unknown command %q (run 'nephele help')", args[0]))
	}
}

func parseJSONOnlyFlag(args []string) (bool, error) {
	jsonOut := false
	for _, a := range args {
		if a == "--json" {
			jsonOut = true
			continue
		}
		return false, diag.Contract("err_unknown_flag", fmt.Sprintf("unsupported flag %q", a))
	}
	return jsonOut, nil
}

func cmdHelp(jsonOut bool, w io.Writer) error {
	if jsonOut {
		return writeJSON(w, map[string]any{
			"ok":       true,
			"command":  "help",
			"commands": registeredCommands,
		})
	}
	fmt.Fprintln(w, "nephele — Local-First Android DPC & Declarative Profile Isolation Control Plane")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Commands:")
	for _, c := range registeredCommands {
		fmt.Fprintf(w, "  %-16s %s\n", c.Name, c.Description)
	}
	return nil
}

func cmdVersion(jsonOut bool, w io.Writer) error {
	if jsonOut {
		return writeJSON(w, map[string]any{
			"ok":      true,
			"command": "version",
			"version": version,
			"commit":  commit,
		})
	}
	fmt.Fprintf(w, "nephele %s (%s)\n", version, commit)
	return nil
}

func cmdVerifyTarget(args []string, w io.Writer) error {
	var (
		userSet bool
		userID  int
		pkg     string
		jsonOut bool
	)

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			jsonOut = true
		case "--user":
			if i+1 >= len(args) {
				return diag.Contract("err_missing_flag_value", "--user requires an integer value")
			}
			i++
			parsed, err := strconv.Atoi(args[i])
			if err != nil {
				return diag.Contract("err_invalid_user_id", fmt.Sprintf("invalid integer for --user: %q", args[i]))
			}
			userID = parsed
			userSet = true
		case "--package":
			if i+1 >= len(args) {
				return diag.Contract("err_missing_flag_value", "--package requires a package name")
			}
			i++
			pkg = args[i]
		default:
			return diag.Contract("err_unknown_flag", fmt.Sprintf("unsupported flag %q", args[i]))
		}
	}

	if !userSet {
		return diag.Contract("err_missing_required_flag", "--user is required")
	}
	if err := secmodel.ValidateTargetUser(userID); err != nil {
		return err
	}
	if err := secmodel.ValidatePackageName(pkg); err != nil {
		return err
	}

	if jsonOut {
		return writeJSON(w, map[string]any{
			"ok":      true,
			"command": "verify-target",
			"user_id": userID,
			"package": pkg,
		})
	}
	fmt.Fprintf(w, "OK target user=%d package=%s\n", userID, pkg)
	return nil
}

func writeJSON(w io.Writer, payload any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		return diag.Runtime("err_json_encode", err.Error())
	}
	return nil
}

func writeErr(w io.Writer, err error) {
	fmt.Fprintf(w, "error: %v\n", err)
}
