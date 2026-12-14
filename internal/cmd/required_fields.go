/*
Copyright 2026-present RAYNET s.r.o.
SPDX-License-Identifier: MIT
*/

package cmd

import (
	"fmt"
	"net/http"

	"github.com/raynetcrm/raynet-cli/internal/client"
	"github.com/spf13/cobra"
)

// requiredFieldColumns are the default table columns of `required-fields`.
var requiredFieldColumns = []string{"name", "systemRequired", "customField", "businessCasePhases", "activityStatuses"}

// newRequiredFieldsCmd builds `<entity> required-fields`: the entity's
// required fields and the conditions they apply under, as an administrator
// set them (GET /requiredField/<path>/). The list comes whole, without paging.
func newRequiredFieldsCmd(a *app, s *entitySpec) *cobra.Command {
	var columns []string
	c := &cobra.Command{
		Use:   "required-fields",
		Short: fmt.Sprintf("List the fields %s requires and when", withArticle(s.use)),
		Long: fmt.Sprintf(`List the fields %s requires: the system-required ones and those an administrator made
required in the CRM settings, with their conditions (GET /requiredField/%s/).

A field missing from the list is optional. Without businessCasePhases and activityStatuses a
field is always required; businessCasePhases limits it to the listed business case types and
phases (ids), activityStatuses to the listed activity statuses. A field's name is its key in
the create and update body; a custom field's is its internal name. A required BOOLEAN custom
field counts as filled only when true; addresses.* fields belong to a company's primary address.

The API does not enforce these on create or update; the CRM's web and mobile apps do.`, withArticle(s.use), s.path),
		Example: fmt.Sprintf("  raynet %s required-fields\n  raynet %s required-fields --jq '.[] | select(.systemRequired | not) | .name'", s.use, s.use),
		Args:    cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if columns == nil {
				columns = requiredFieldColumns
			}
			cl, err := a.resolveClient()
			if err != nil {
				return err
			}
			resp, err := cl.Do(http.MethodGet, "/requiredField/"+s.path+"/", nil, nil)
			if err != nil {
				return err
			}
			page, err := client.DecodeListPage(resp)
			if err != nil {
				return err
			}
			records, err := decodeRecords(page.Records, "required field")
			if err != nil {
				return err
			}
			return a.printRecords(records, columns)
		},
	}
	c.Flags().StringSliceVar(&columns, "columns", nil, "table columns, comma-separated")
	return c
}
