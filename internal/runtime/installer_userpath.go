package runtime

import (
	"fmt"

	"github.com/spcfork/magnolia/internal/userpath"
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
	changed, warning, err := userpath.Add(dir.stringContent())
	if err != nil {
		return errObj(fmt.Sprintf("PATH update failed: %v", err)), nil
	}
	return ObjectValue{"type": AtomValue("ok"), "changed": BoolValue(changed), "warning": MakeString(warning)}, nil
}
