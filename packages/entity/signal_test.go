package entity

import (
	"strings"
	"testing"
)

func TestSignalScan_DestMatchesQuery(t *testing.T) {
	sel := SignalsByBusinessQuery[strings.Index(SignalsByBusinessQuery, "SELECT")+len("SELECT") : strings.Index(SignalsByBusinessQuery, "FROM")]
	if cols, dest := len(strings.Split(sel, ",")), len((&SignalScan{}).Dest()); cols != dest {
		t.Errorf("query selects %d columns, Dest has %d", cols, dest)
	}
}
