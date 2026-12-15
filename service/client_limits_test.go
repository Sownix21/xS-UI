package service

import (
	"encoding/json"
	"testing"

	"github.com/Sownix21/xS-UI/database/model"
)

func TestClientLimitEdits(t *testing.T) {
	db := clientTestDB(t)
	client := createClient(t, db, &model.Client{Name: "alice", DisabledFormats: 20, IPLimit: 2, ConnectionLimit: 8})
	var svc ClientService
	for _, test := range []struct {
		act              string
		edit             map[string]any
		wantIP, wantConn uint32
	}{
		{"editbulk", map[string]any{"connectionLimit": 12}, 2, 12},
		{"editbulk", map[string]any{"ipLimit": 3, "connectionLimit": 8}, 3, 8},
		{"editbulk", map[string]any{}, 3, 8},
		{"edit", map[string]any{"ipLimit": 0}, 0, 8},
		{"edit", map[string]any{"connectionLimit": 0}, 0, 0},
	} {
		fields := map[string]any{"id": client.Id, "name": "alice", "config": map[string]any{}, "links": []any{}, "inbounds": []any{}}
		for k, v := range test.edit {
			fields[k] = v
		}
		var payload any = fields
		if test.act == "editbulk" {
			payload = []any{fields}
		}
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = svc.Save(db, test.act, raw, "localhost"); err != nil {
			t.Fatal(err)
		}
		got := reload(t, db, client.Id)
		limits, err := readClientLimits(db)
		if err != nil {
			t.Fatal(err)
		}
		if got.DisabledFormats != 20 || got.IPLimit != test.wantIP || got.ConnectionLimit != test.wantConn ||
			limits["alice"].IPs != test.wantIP || limits["alice"].Connections != test.wantConn {
			t.Fatalf("wrong persisted or runtime limits after %s: %d, %d, %v", test.act, got.IPLimit, got.ConnectionLimit, limits)
		}
	}
}
