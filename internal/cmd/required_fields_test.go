/*
Copyright 2026-present RAYNET s.r.o.
SPDX-License-Identifier: MIT
*/

package cmd

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

// requiredFieldEntities are the commands whose entity GET /requiredField/
// supports, with the entityName each one sends.
var requiredFieldEntities = []struct{ use, entityName string }{
	{"company", "company"},
	{"person", "person"},
	{"lead", "lead"},
	{"business-case", "businessCase"},
	{"offer", "offer"},
	{"sales-order", "salesOrder"},
	{"project", "project"},
	{"product", "product"},
	{"price-list", "priceList"},
	{"task", "task"},
	{"meeting", "meeting"},
	{"event", "event"},
	{"email", "email"},
	{"letter", "letter"},
	{"phone-call", "phoneCall"},
}

func TestRequiredFields_ReadsTheEntitysRequiredFields(t *testing.T) {
	for _, e := range requiredFieldEntities {
		t.Run(e.use, func(t *testing.T) {
			h := newHarness(t)
			h.api.reply("GET", "/requiredField/"+e.entityName+"/", 200, `{"success":"true","data":[
				{"name":"name","customField":false,"systemRequired":true},
				{"name":"description","customField":false,"systemRequired":false,
				 "businessCasePhases":[{"businessCaseType":1,"businessCasePhase":[3,4]}]},
				{"name":"Cislo_smlouvy_5c1a2","customField":true,"systemRequired":false,"activityStatuses":["COMPLETED"]}]}`)

			res := h.run(e.use, "required-fields")

			if res.err != nil {
				t.Fatalf("err = %v", res.err)
			}
			req := h.api.lastRequest()
			if req.method != "GET" || req.path != "/requiredField/"+e.entityName+"/" {
				t.Errorf("request = %s %s, want GET /requiredField/%s/", req.method, req.path, e.entityName)
			}
			want := "name\tsystemRequired\tcustomField\tbusinessCasePhases\tactivityStatuses\n" +
				"name\ttrue\tfalse\t\t\n" +
				"description\tfalse\tfalse\t[{\"businessCasePhase\":[3,4],\"businessCaseType\":1}]\t\n" +
				"Cislo_smlouvy_5c1a2\tfalse\ttrue\t\t[\"COMPLETED\"]\n"
			if res.stdout != want {
				t.Errorf("stdout =\n%q\nwant\n%q", res.stdout, want)
			}
		})
	}
}

func TestRequiredFields_JSONPrintsTheRecords(t *testing.T) {
	h := newHarness(t)
	h.api.reply("GET", "/requiredField/company/", 200, `{"success":"true","data":[{"name":"name","customField":false,"systemRequired":true}]}`)

	res := h.run("company", "required-fields", "--json")

	if res.err != nil {
		t.Fatalf("err = %v", res.err)
	}
	if !strings.Contains(res.stdout, `"systemRequired": true`) {
		t.Errorf("stdout = %q, want the JSON records", res.stdout)
	}
}

func TestRequiredFields_OnlyWhereTheAPIHasIt(t *testing.T) {
	for _, use := range []string{"invoice", "user-account", "activity"} {
		t.Run(use, func(t *testing.T) {
			h := newHarness(t)

			res := h.run(use, "--help")

			if res.err != nil {
				t.Fatalf("err = %v", res.err)
			}
			if strings.Contains(res.stdout, "required-fields") {
				t.Errorf("%s help offers required-fields:\n%s", use, res.stdout)
			}
		})
	}
}

func TestEntityList_IncludeSendsIncludeParameter(t *testing.T) {
	for _, use := range []string{"company", "person"} {
		t.Run(use, func(t *testing.T) {
			h := newHarness(t)
			h.api.reply("GET", "/"+use+"/", 200, `{"success":true,"totalCount":1,"data":[
				{"id":1,"relationships":[{"id":5,"company":{"id":7,"name":"Acme"}}]}]}`)

			res := h.run(use, "list", "--include", "relationships", "--columns", "id,relationships")

			if res.err != nil {
				t.Fatalf("err = %v", res.err)
			}
			want := url.Values{"offset": {"0"}, "limit": {"30"}, "include": {"relationships"}}
			if got := h.api.lastRequest().query; !reflect.DeepEqual(got, want) {
				t.Errorf("query = %v, want %v", got, want)
			}
			if !strings.Contains(res.stdout, `"name":"Acme"`) {
				t.Errorf("stdout = %q, want the relationships column", res.stdout)
			}
		})
	}
}

func TestEntityList_IncludeOnlyWhereTheAPIHasIt(t *testing.T) {
	h := newHarness(t)

	res := h.run("lead", "list", "--include", "relationships")

	if res.err == nil || !strings.Contains(res.err.Error(), "unknown flag: --include") {
		t.Errorf("err = %v, want unknown flag --include", res.err)
	}
}
