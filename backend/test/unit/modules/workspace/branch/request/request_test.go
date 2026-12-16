package request_test

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin/binding"

	"hrgo/backend/internal/modules/workspace/branch/request"
)

func TestBranchNameLength(t *testing.T) {
	atLimit := strings.Repeat("က", 150)
	tooLong := atLimit + "က"

	cases := map[string]struct {
		input any
		valid bool
	}{
		"create at limit":   {request.CreateBranchRequest{BranchName: atLimit}, true},
		"create over limit": {request.CreateBranchRequest{BranchName: tooLong}, false},
		"update at limit":   {request.UpdateBranchRequest{BranchName: &atLimit}, true},
		"update over limit": {request.UpdateBranchRequest{BranchName: &tooLong}, false},
		"update omitted":    {request.UpdateBranchRequest{}, true},
	}

	for name, tc := range cases {
		err := binding.Validator.ValidateStruct(tc.input)
		if (err == nil) != tc.valid {
			t.Errorf("%s: valid = %v, error = %v", name, tc.valid, err)
		}
	}
}
