package spec

import "testing"

// The names published up to raff-go v0.9.1 keep their type and value, so code
// written against them compiles and sends the same value.
func TestPublishedNames(t *testing.T) {
	var status ListVMsParamsStatus = Booting
	var role CreateDatabaseUserRequestRole = Readonly
	var backup DatabaseBackupBackupType = OnDemand
	for got, want := range map[string]string{string(status): "booting", string(role): "readonly", string(backup): "on_demand"} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	if !status.Valid() || !role.Valid() || !backup.Valid() {
		t.Error("a published name is not a valid value of its type")
	}
}
