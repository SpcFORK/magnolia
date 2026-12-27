package main

import (
	"fmt"
	"strings"
)

// This runtime primitive is called only after the user requests a PATH update.
func (c *Context) rtInstallerAddPath(args []Value) (Value, *runtimeError) {
	if e := c.requireArgLen("___runtime_installer_add_path", args, 1); e != nil {
		return nil, e
	}
	dir, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{reason: "___runtime_installer_add_path expects a string"}
	}
	changed, warning, err := installerAddUserPath(dir.stringContent())
	if err != nil {
		return errObj(fmt.Sprintf("PATH update failed: %v", err)), nil
	}
	return ObjectValue{"type": AtomValue("ok"), "changed": BoolValue(changed), "warning": MakeString(warning)}, nil
}

// The comparison deliberately does not expand variables or resolve links.
func installerWindowsPathValue(existing, dir string) (string, bool) {
	key := func(s string) string { return strings.TrimRight(strings.ReplaceAll(s, "/", "\\"), "\\") }
	for _, entry := range strings.Split(existing, ";") {
		if strings.EqualFold(key(entry), key(dir)) {
			return existing, false
		}
	}
	sep := ";"
	if existing == "" || strings.HasSuffix(existing, ";") {
		sep = ""
	}
	return existing + sep + dir, true
}
